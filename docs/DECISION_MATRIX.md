# Matrice de décision — Architecture ThrottleX

## Critères et pondération

| #   | Critère                   | Poids | Description                                                      |
| --- | ------------------------- | ----- | ---------------------------------------------------------------- |
| C1  | Scalabilité horizontale   | 25%   | Capacité à ajouter des instances sans re-configuration           |
| C2  | Exactitude des compteurs  | 20%   | Garantie qu'aucun dépassement de quota ne se produit sous charge |
| C3  | Latence p99               | 20%   | Temps de réponse au 99e percentile (objectif < 50ms)             |
| C4  | Simplicité opérationnelle | 15%   | Facilité de déploiement, monitoring, rollback                    |
| C5  | Coût infrastructure       | 10%   | Coût des ressources (instances, mémoire, réseau)                 |
| C6  | Maintenabilité 3-5 ans    | 10%   | Évolutivité du code, dette technique, compétences requises       |

## Notation (1 = faible, 5 = excellent)

| Critère             | Poids | Option A — Stateless + Redis | Option B — In-memory + Sticky Sessions |
| ------------------- | ----- | :--------------------------: | :------------------------------------: |
| C1 — Scalabilité    | 25%   |            **5**             |                   2                    |
| C2 — Exactitude     | 20%   |            **5**             |                   3                    |
| C3 — Latence p99    | 20%   |              4               |                 **5**                  |
| C4 — Simplicité ops | 15%   |            **4**             |                   2                    |
| C5 — Coût infra     | 10%   |              3               |                 **4**                  |
| C6 — Maintenabilité | 10%   |            **5**             |                   3                    |

## Score pondéré

| Option                     | Calcul                                                |  Score   |
| -------------------------- | ----------------------------------------------------- | :------: |
| **A — Stateless + Redis**  | 5×0.25 + 5×0.20 + 4×0.20 + 4×0.15 + 3×0.10 + 5×0.10 = | **4.35** |
| **B — In-memory + Sticky** | 2×0.25 + 3×0.20 + 5×0.20 + 2×0.15 + 4×0.10 + 3×0.10 = | **3.10** |

## Analyse par critère

### C1 — Scalabilité (Poids 25%)

- **Option A (5/5)** : Chaque instance est stateless. Ajout/retrait d'instances transparent. Redis est le point de coordination unique.
- **Option B (2/5)** : Les sticky sessions imposent un routage par affinité. L'ajout d'une instance nécessite un rebalancement du load balancer et une redistribution des sessions.

### C2 — Exactitude (Poids 20%)

- **Option A (5/5)** : Scripts Lua atomiques dans Redis garantissent qu'il n'y a jamais de race condition. INCR+EXPIRE en une seule opération.
- **Option B (3/5)** : Compteurs locaux exacts par instance, mais les requêtes routées vers une mauvaise instance (failover, rebalance) peuvent contourner les limites.

### C3 — Latence (Poids 20%)

- **Option A (4/5)** : RTT réseau vers Redis (~0.5-2ms LAN). Atténué par pipeline et cache local (TTL 2s).
- **Option B (5/5)** : Accès mémoire locale (< 1µs). Latence minimale absolue.

### C4 — Simplicité opérationnelle (Poids 15%)

- **Option A (4/5)** : Docker compose standard (API + Redis). Health checks simples. Redis managé disponible chez tous les cloud providers.
- **Option B (2/5)** : Configuration du sticky routing complexe. Gestion des sessions lors des déploiements rolling update. Monitoring de la répartition des sessions.

### C5 — Coût infrastructure (Poids 10%)

- **Option A (3/5)** : Nécessite une instance Redis dédiée (ou managée). Coût additionnel mais modéré.
- **Option B (4/5)** : Pas de composant externe. Mémoire des instances API suffit. Coût inférieur.

### C6 — Maintenabilité 3-5 ans (Poids 10%)

- **Option A (5/5)** : Code stateless testable unitairement. Redis est un standard de l'industrie avec une communauté active et un écosystème mature.
- **Option B (3/5)** : Logique de synchronisation et de re-routage à maintenir. Risque de complexité accidentelle en cas d'évolution (multi-region, HA).

## Décision

→ **Option A retenue** avec un score de **4.35/5** contre 3.10/5 pour l'Option B.

L'écart est principalement dû à la scalabilité (+3 points pondérés), l'exactitude (+2 points) et la maintenabilité (+2 points). Le seul avantage de l'Option B (latence brute) est atténué par le cache local et le pipeline Redis.

Voir [ADR-001](adr/001-architecture-choice.md) pour la note d'arbitrage complète.
