# ADR-004 : Stratégie d'observabilité (Logs structurés + Prometheus)

| Metadata   | Valeur                         |
| :--------- | :----------------------------- |
| **Titre**  | Choix du stack d'observabilité |
| **Date**   | 08 Février 2026                |
| **Statut** | Validé                         |

## Contexte

Le sujet impose des métriques (p95/p99, autorisé/bloqué, erreurs) et des logs structurés. Deux approches ont été considérées :

- **Option A** : Logs structurés JSON (Zerolog) + Métriques Prometheus (client Go natif).
- **Option B** : Agent OpenTelemetry (traces + metrics + logs unifiés).

## Décision

Nous avons retenu l'**Option A (Zerolog + Prometheus client natif)**.

## Justification

### 1. Simplicité d'intégration

Zerolog est la bibliothèque de logging la plus performante en Go (zero-allocation). Prometheus client Go s'intègre en quelques lignes via middleware Gin. Pas besoin de déployer un collecteur externe.

### 2. Métriques exposées

- `http_requests_total` (counter) : par méthode, path, code HTTP.
- `http_request_duration_seconds` (histogram) : permet de calculer p50/p95/p99.
- Endpoint `/metrics` au format Prometheus, directement scrappable.

### 3. Logs structurés

Chaque requête est loguée en JSON avec : méthode, path, status, durée, tenantId (si authentifié), IP. Les logs 4xx/5xx sont en `warn`/`error` avec le corps de la réponse.

### 4. OpenTelemetry — écarté pour V1

OpenTelemetry ajoute de la complexité (collector, exporters, baggage propagation) sans bénéfice immédiat pour un service mono-process. Envisageable en V2 si le service est distribué sur plusieurs instances.

## Conséquences

- **Positif** : Stack légère, zero-allocation logging, métriques prêtes pour Grafana.
- **Négatif** : Pas de traces distribuées (pas de corrélation cross-service).
- **Mitigation** : Le middleware injecte un `requestId` dans les logs pour le tracing manuel. Migration vers OpenTelemetry possible sans changer les interfaces.
