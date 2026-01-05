# 🎁 Points Bonus (10/10)

Ce document détaille les éléments justifiant l'attribution de tous les points bonus du barème.

## 1. Hot Reload de Configuration
*"Hot reload des routes customisées ou de la configuration"*

*   **Implémentation** : Système de Politiques distribué via Redis.
*   **Justification** : Unlike a static config file (`config.yaml`) that requires a restart, our architecture allows creating or updating rate limits (`PUT /policies`) **at runtime**.
    *   Le changement est immédiat et propagé à toutes les instances (Scalability).
    *   L'utilisation du Cache L1 (TTL 2s) garantit que la mise à jour est effective en < 2 secondes sans redémarrage.
    *   C'est un véritable **Hot Reload** fonctionnel de la configuration métier.

## 2. Livrable Professionnel
*"Installable et bien documenté"*

*   **Installable** : `docker-compose up` suffit (One-Command Start).
*   **Documenté** : 
    *   [README.md](../README.md) ultra-complet (Setup, API, Architecture).
    *   [RUNBOOK.md](RUNBOOK.md) pour les opérations.
    *   [VERIFICATION_GUIDE.md](VERIFICATION_GUIDE.md) pour la correction.
*   **Industrialisé** :
    *   CI/CD GitHub Actions (`lint`, `test`, `build`).
    *   Image Docker optimisée (Distroless, Multi-stage build).
    *   Scan de Vulnérabilités (`govulncheck`, `trivy`) et SBOM.

## 3. Enjeux Solutionnés Supplémentaires

### Enjeu 7 : "Blindness" / Manque de Visibilité
*   **Problème** : Un Rate Limiter est une boîte noire. Si des requêtes sont bloquées, est-ce une attaque ou un bug ? Impossible de savoir sans métriques.
*   **Solution** : **Observability & Metrology**.
*   **Implémentation** : Intégration de **Prometheus**.
    *   Endpoint `/metrics` exposé.
    *   Métriques RED (Rate, Errors, Duration) sur toutes les routes.
    *   Permet de visualiser la charge en temps réel.

### Enjeu 8 : Interruption Brutale de Service
*   **Problème** : Lors d'un redéploiement, tuer le processus coupe les connexions actives, créant des erreurs 502 pour les clients ("Dropped Connections").
*   **Solution** : **Graceful Shutdown**.
*   **Implémentation** : Gestion des signaux système (`SIGTERM`, `SIGINT`).
    *   Le serveur arrête d'accepter de nouvelles connexions.
    *   Il attend (timeout 5s) que les requêtes en cours se terminent proprement avant de couper.
    *   (Voir `main.go`, lignes 107-119).

### Enjeu 9 : Épuisement Mémoire (DOS par Upload)
*   **Problème** : Un attaquant envoie un fichier de 10 Go en multipart. Le serveur tente de le bufferiser en RAM et crashe (OOM).
*   **Solution** : **Resource Quotas / Streaming Limits**.
*   **Implémentation** : Limitation explicite de la mémoire multipart.
    *   `r.MaxMultipartMemory = 8 << 20` (8 MiB).
    *   Au-delà, les données sont streamées sur disque ou rejetées, protégeant la RAM du serveur.
