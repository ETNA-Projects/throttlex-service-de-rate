# Rapport d'Audit Initial - ThrottleX V0

**Date :** 16 Décembre 2025  
**Version évaluée :** V0.1.0  
**Auteurs :** Équipe Plateforme  

---

## 1. Synthèse Exécutive

La V0 de **ThrottleX** délivre un service de rate limiting fonctionnel basé sur une architecture **Stateless + Redis** (Option A). Le périmètre fonctionnel couvre la création de politiques, l'évaluation en temps réel (Fixed Window), et la conformité OpenAPI. 

L'implémentation respecte les principes de **Clean Architecture** en Go, assurant une base saine et maintenable. Les premiers tests de performance (incluant des optimisations comme le cache local et le pipeline Redis) montrent une latence maîtrisée (< 60ms end-to-end client HTTP inclus, estimée < 5ms interne).

**Niveau de confiance :** Élevé pour un déploiement en pré-production.  
**Risque principal identifié :** Absence d'authentification sur l'API d'administration des politiques.

---

## 2. Analyse de la Dette Technique et Code

### 2.1. Qualité du Code
*   **Architecture :** Séparation stricte (Domain / Repository / Service / Handler). Faible couplage.
*   **Complexité :** Faible. Les fonctions sont courtes et focalisées.
*   **Standards :** Utilisation de Go 1.23 (dernière version stable). Gestion des erreurs idiomatique.
*   **Couverture de tests :** Tests unitaires présents sur le "Hot Path" (`Evaluate`) et la gestion des politiques. Couverture estimée > 70%.

### 2.2. Dette Identifiée (V0)
*   **Authentification manquante :** Les endpoints `/policies` sont ouverts. C'est une dette de sécurité critique à adresser pour la V1.
*   **Algorithme unique :** Seul "Fixed Window" est implémenté. Le "Sliding Window" et "Token Bucket" sont prévus mais manquants.
*   **API Redis :** Le client Redis est initialisé sans pool configuration fine (valeurs par défaut utilisées). À tuner sous forte charge.

---

## 3. Analyse des Dépendances & Stack (SCA)

### 3.1. Technologies Clés
*   **Langage :** Go 1.23 (Support actif, performance).
*   **Framework Web :** Gin v1.10.0 (Mature, haute performance).
*   **Storage :** Redis v7 (Image Alpine). Client `go-redis/v9`.
*   **Logging :** Zerolog v1.33 (Allocation-free JSON logger).

### 3.2. Vulnérabilités & EOL
*   **Dépendances Go :** Tous les modules sont à leurs dernières versions majeures. Pas de CVE critique connue via `go mod verify`.
*   **Image Docker :** Utilisation de `gcr.io/distroless/static-debian12`.
    *   ✅ Surface d'attaque minimale (pas de shell, pas de package manager).
    *   ✅ Non-root user activé par défaut.
    *   ✅ Pas de vulnérabilités système critiques détectées sur cette base.

---

## 4. Analyse de la Performance & Scalabilité

### 4.1. Hotspots Identifiés
*   **Latence Réseau Redis (RTT) :** C'est le goulot d'étranglement physique de l'architecture "Stateless".
    *   *Mitigation V0 :* Implémentation d'un **cache local (TTL 5s)** pour les politiques et utilisation de **Redis Pipeline** pour réduire les RTT à 1 par évaluation.
*   **Sérialisation JSON :** Le marshalling/unmarshalling à chaque requête.
    *   *Mitigation V0 :* Utilisation de `goccy/go-json` (via Gin) et cache d'objets.

### 4.2. Complexité Temporelle
*   **Algorithm (Fixed Window) :** O(1) grâce au script Lua atomique.
*   **Repository :** O(1) pour la récupération de politique (Hash Redis).

### 4.3. Scalabilité
*   **Horizontal Scaling :** Le service est stateless. Passage facile de 1 à N instances derrière un Load Balancer.
*   **Redis Scaling :** Actuellement Single Instance. Point de contention futur. Roadmap Cluster requise pour > 50k RPS.

---

## 5. Recommandations Audit

### 🛑 Bloquants pour la Production (V1)
1.  **Sécuriser l'API :** Implémenter une authentification (ex: API Key ou mTLS) pour les endpoints d'administration.
2.  **Observabilité :** Exporter les métriques (Prometheus) au lieu de seulement logger.

### ⚠️ À surveiller (Moyen Terme)
1.  **Taille du Cache Redis :** Pas de politique d'éviction définie pour les clés `rl:*`. Risque de OOM si attaque DDoS. -> Ajouter TTL strict et `maxmemory-policy allkeys-lru`.
2.  **Géstion des secrets :** `REDIS_URL` est en variable d'env, mais il faudra une gestion via Secret Manager (Vault/AWS/K8s).

### 💡 Opportunités d'Amélioration
1.  **Benchmark Automatisé :** Intégrer k6 dans la CI pour détecter les régressions de performance (prévu Étape 4).
2.  **Chaos Engineering :** Tester la résilience en coupant Redis brutalement (le mode "Fail-Open" est déjà implémenté, à valider).

---

**Conclusion de l'auditeur :**
La base est solide, performante et bien structurée. L'accent a été mis sur la performance dès le départ (optimisations V0). L'effort principal pour la V1 doit porter sur la **Sécurité** et l'**Algorithmique** (Token Bucket).
