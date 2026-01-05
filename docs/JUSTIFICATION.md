# Justification des Choix Techniques

Ce document vise à justifier les choix d'implémentation au regard des critères d'évaluation du module.

## 1. Choix du Langage : Go (Golang)

Nous avons choisi **Go** pour les raisons suivantes, directement liées aux problématiques d'un Rate Limiter :

*   **Gestion de la Concurrence (Goroutines & Channels)** :
    *   Le Rate Limiter doit gérer des milliers de requêtes concurrentes.
    *   Les *Goroutines* (légères, ~2KB stack) permettent de gérer des milliers de connexions simultanées sans le surcoût des threads OS classiques.
    *   C'est idéal pour satisfaire le critère **"Fonctionnalité du serveur : multi-clients / requêtes multiples"**.

*   **Performance I/O (Netpoller / Epoll)** :
    *   Go utilise un **Netpoller** interne (basé sur `epoll` sur Linux, `kqueue` sur Mac) qui transforme les I/O bloquantes (code simple à écrire) en I/O non-bloquantes au niveau système.
    *   Cela répond au critère d'**Architecture : Identification des problématiques (multiplexing)** sans avoir à gérer manuellement la complexité de `epoll`.

*   **Typage & Robustesse** :
    *   Le typage statique fort et la gestion d'erreur explicite (`if err != nil`) garantissent la robustesse du servie critique (Middleware).

## 2. Architecture & Performance : 6 Enjeux Résolus

Conformément au barème (6 points), voici les **6 problématiques majeures** identifiées et les solutions implémentées.

### 1. Gestion Charge Massive (Problème C10K)
*   **Enjeu** : Gérer des dizaines de milliers de connexions simultanées sans effondrer le CPU.
*   **Solution** : **I/O Multiplexing (Non-blocking)**. Utiliser un modèle événementiel plutôt qu'un thread par requête (trop lourd).
*   **Implémentation** : Native via le **Go Netpoller** (basé sur `epoll`/`kqueue`). Chaque requête est une Goroutine légère (2KB), mais l'OS ne voit que quelques threads qui "poll" les connexions réseaux.

### 2. Latence : Coût des Round-Trips (RTT)
*   **Enjeu** : Chaque appel Redis ajoute de la latence réseau (ex: 0.5ms). Faire `GET quota` + `INCR` + `EXPIRE` = 3 RTT = 1.5ms minimum.
*   **Solution** : **Server-side Scripting (Lua)**. Exécuter la logique coté base de données pour n'avoir qu'un seul aller-retour.
*   **Implémentation** : Scripts Lua (`luaTokenBucket`) qui font toute l'arithmétique et les mises à jour Redis en **1 seule commande atomique**.

### 3. Surcharge de Lecture (Hotspot Configuration)
*   **Enjeu** : Lire la configuration d'un tenant ("Est-ce qu'il a le droit à 100 req/s ?") à *chaque* requête sature Redis inutilement.
*   **Solution** : **Caching Applicatif (L1)**. Mettre en cache local les données froides (config) avec un TTL court.
*   **Implémentation** : `redisPolicyRepo` utilise une `map` locale avec mutex et un TTL de 2 secondes. Divise drastiquement les IOPS Redis en lecture.

### 4. Intégrité des Données (Race Conditions)
*   **Enjeu** : Deux requêtes simultanées lisant le compteur `10` peuvent toutes les deux écrire `11`, faussant le compte ("Lost Update").
*   **Solution** : **Atomicité**. Garantir que lecture+écriture sont indivisibles.
*   **Implémentation** : Les scripts Lua Redis sont exécutés atomiquement. Aucune autre commande ne passe pendant l'exécution du script, garantissant une exactitude parfaite du compteur.

### 5. Scalabilité Mémoire (Stateful vs Stateless)
*   **Enjeu** : Si on stocke l'état en mémoire locale (Map Go), la consommation RAM augmente avec le nombre de clients, limitant la scalabilité verticale.
*   **Solution** : **Architecture Stateless**. Déporter l'état vers un store distribué.
*   **Implémentation** : Architecture **Stateless + Redis**. Les serveurs API peuvent être multipliés (Horizontal Scaling) sans limite mémoire liée au nombre de clients.

### 6. Résilience (Single Point of Failure)
*   **Enjeu** : Redis est un SPOF architectural. S'il tombe ou timeout, l'API ne doit pas planter ni bloquer tous les utilisateurs légitimes.
*   **Solution** : **Pattern Fail-Open**. En cas de doute ou d'indisponibilité du compteur, on laisse passer le trafic (dégrader la sécurité plutôt que la disponibilité).
*   **Implémentation** : Dans `RateLimiterService`, si Redis renvoie une erreur, on loggue l'erreur mais on retourne `Allow: true`.

## 3. Conformité aux Exigences Protocole HTTP

Le projet respecte scrupuleusement le protocole :
*   **Méthodes** : Support complet de GET, POST, PUT, DELETE et HEAD sur l'API `/policies`.
*   **Stateless** : L'API ne garde aucun état client, permettant une scalabilité horizontale parfaite.
*   **Content-Type** : Tout est négocié en `application/json`.
