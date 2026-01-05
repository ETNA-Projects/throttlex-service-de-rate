# ADR-001 : Architecture Stateless + Redis

| Metadata | Valeur |
| :--- | :--- |
| **Titre** | Choix de l'Architecture de Rate Limiting |
| **Date** | 05 Janvier 2026 |
| **Statut** | Validé |

## Contexte
Pour le service ThrottleX, nous devions choisir entre deux architectures pour stocker et gérer les compteurs de requêtes :
*   **Option A** : Stateless + KV partagé (Redis).
*   **Option B** : In-memory + Sticky Sessions.

Les contraintes principales sont :
*   Scalabilité horizontale.
*   Exactitude des compteurs (pas de dépassement de quota).
*   Latence faible (< 50ms p99).

## Décision
Nous avons retenu l'**Option A (Stateless + Redis)**.

## Justification

### 1. Scalabilité & Simplicité
L'approche Stateless permet d'ajouter des instances de l'API (`throttlex-api`) sans complexité de routage (pas besoin de Sticky Sessions au niveau du Load Balancer). N'importe quelle instance peut traiter n'importe quelle requête.

### 2. Atomicité & Exactitude
Redis permet, via des scripts Lua, d'effectuer des opérations atomiques (`GET` + `INCR` + `EXPIRE`) garantissant qu'il n'y a pas de race condition, même avec plusieurs instances concurrentes. L'option B aurait nécessité une logique de synchronisation complexe ou aurait sacrifié la précision (Eventual Consistency).

### 3. Résilience (Fail-Open)
L'architecture découplée permet d'implémenter facilement un mode "Fail-Open". Si Redis tombe, le service reste UP (mais laisse passer le trafic), ce qui est préférable à un déni de service complet pour une brique middleware.

### Conséquences
*   **Positif** : Déploiement simple (Docker/K8s), code Go stateless facile à tester.
*   **Négatif** : Latence réseau additionnelle (RTT vers Redis).
*   **Mitigation** : Utilisation de Redis Pipeline et optimisation de la sérialisation pour maintenir la latence < 10ms.
