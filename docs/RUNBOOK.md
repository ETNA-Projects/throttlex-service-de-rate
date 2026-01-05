# Runbook - ThrottleX Service

**Service:** ThrottleX (Rate Limiting)
**Version:** V0.1.0
**Responsable:** Équipe Plateforme

## 1. Description du Service
Service de Rate Limiting multi-tenant (Stateless) backed par Redis.
Il fournit une API HTTP pour :
- Définir des politiques de quotas (`/policies`).
- Évaluer les requêtes en temps réel (`/evaluate`).

## 2. Déploiement & Démarrage

### Pré-requis
- Docker & Docker Compose
- Redis 7+

### Commandes de Run (Local)
```bash
# Démarrer le stack (API + Redis)
docker-compose up -d

# Vérifier la santé
curl localhost:8080/health
# Réponse attendue : {"status":"UP","redis":"UP"}
```

### Configuration (Variables d'Env)
| Variable | Description | Défaut |
| :--- | :--- | :--- |
| `PORT` | Port d'écoute HTTP | `8080` |
| `REDIS_URL` | Hôte Redis | `localhost:6379` |
| `GIN_MODE` | Mode debug/release | `debug` |

## 3. Monitoring & Observabilité

### Logs
Les logs sont structurés en JSON (stdout).
Rechercher les erreurs :
```bash
docker logs throttlex-api | grep '"level":"error"'
```

### Métriques Clés
- **Latence (p95)** : Doit rester < 50ms.
- **Taux d'erreur** : Doit être < 1%.
- **Redis CPU** : Surveiller que le CPU Redis ne sature pas (processus mono-thread).

## 4. Gestion des Incidents (Troubleshooting)

### Incident A : Latence élevée (> 100ms)
1. Vérifier si Redis est surchargé (`redis-cli info cpu`).
2. Vérifier la latence réseau entre l'API et Redis (`redis-cli --latency`).
3. Si Redis est le goulot :
    - Augmenter les ressources CPU de Redis.
    - Vérifier si des clés n'ont pas de TTL (risque de mémoire pleine).

### Incident B : Redis Down (Panne)
- Le service est configuré en mode **Fail-Open**.
- **Impact** : Les requêtes passeront (Allow=true) même si Redis est down. Les quotas ne sont plus appliqués.
- **Action** : Relancer Redis (`docker-compose restart redis`).

### Incident C : Erreurs 500 en boucle
- Vérifier les logs applicatifs.
- Vérifier que le format JSON des requêtes est valide.

## 5. Maintenance
- **Purge Redis** : Les clés expirent automatiquement (TTL). Pas de purge manuelle requise sauf incident.
- **Backup** : Persistance RDB/AOF activée par défaut dans l'image Redis officielle.
