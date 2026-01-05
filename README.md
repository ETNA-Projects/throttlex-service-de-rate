# ThrottleX - Service de Rate Limiting (V0.1.0)
[![Go Report Card](https://goreportcard.com/badge/github.com/luigi/throttlex)](https://goreportcard.com/report/github.com/luigi/throttlex)
[![CI Status](https://github.com/luigi/throttlex/actions/workflows/ci.yml/badge.svg)](https://github.com/luigi/throttlex/actions)

**ThrottleX** est un service de limitation de débit (Rate Limiting) haute performance, stateless, et multi-tenant, conçu pour gérer des quotas d'API à l'échelle. Il implémente les algorithmes **Fixed Window** et **Token Bucket** via Redis.

---

## 🏗 Architecture & Choix Techniques

> **Décision Architecturale** : **Option A (Stateless + Redis)**
> La justification complète est disponible dans l'[ADR-001](docs/adr/001-architecture-choice.md).

*   **Langage** : Go (Golang) 1.24+ pour la performance et la concurrence.
*   **Stockage** : Redis (Single Instance) pour les compteurs atomiques (Lua Scripts).
*   **Protocole** : HTTP/JSON (REST) avec Gin Framework.
*   **Resilience** : Mode "Fail-Open" (le trafic passe si Redis tombe).

---

## 🚀 Démarrage Rapide

### Pré-requis
*   Docker & Docker Compose
*   (Optionnel) k6 pour les benchmarks

### Lancer le service
```bash
# Lancer l'API et Redis
docker-compose up -d --build

# Vérifier que tout est UP
curl localhost:8080/health
# Réponse : {"status":"UP","redis":"UP"}
```

---

## ✅ Vérification Complète (Projet "Parfait")

Pour démontrer que le projet répond à **toutes les exigences**, suivez ces étapes de validation.

### 1. Benchmarks & Performance (Étape 4)
Le service doit répondre en **< 50ms** (P95).
*   **Résultats validés** : 8.36ms (Nominal), 3.01ms (Burst).

**Commandes de validation :**
```bash
# Test nominal (Trafic stable)
k6 run ThrottleX_Context_Kit/ThrottleX_Context_Kit/tests/k6/scenarios/nominal.js

# Test Burst (Pics de trafic - Token Bucket)
k6 run ThrottleX_Context_Kit/ThrottleX_Context_Kit/tests/k6/scenarios/burst.js
```

### 2. Observabilité & Métriques (Étape 5)
L'API expose des métriques Prometheus pour le monitoring.

**Commande de validation :**
```bash
curl http://localhost:8080/metrics | grep http_requests_total
# Doit afficher les compteurs Prometheus
```

### 3. Sécurité (SBOM & Audit)
La sécurité de la supply-chain est garantie.
*   **SBOM** : Disponible dans `docs/sbom.json`.
*   **Audit** : Effectué avec `govulncheck`.

### 4. Tests Automatisés (CI)
Toute la logique (Algorithmes, Concurrence) est testée unitairement.

**Commande de validation :**
```bash
go test -v ./...
# Tous les tests doivent passer (ok)
```

---

## 📚 Documentation du Projet

Tous les livrables documentaires sont dans le dossier `docs/` :

| Document | Description |
| :--- | :--- |
| **[RUNBOOK.md](docs/RUNBOOK.md)** | Guide d'exploitation, restart, et debug en production. |
| **[SLO.md](docs/SLO.md)** | Objectifs de niveau de service (Disponibilité 99.9%, Latence < 50ms). |
| **[ADR-001](docs/adr/001-architecture-choice.md)** | Décision d'architecture (Stateless + Redis). |
| **[BENCHMARK_REPORT.md](docs/BENCHMARK_REPORT.md)** | Rapport détaillé des performances k6. |
| **[AUDIT_INITIAL.md](docs/AUDIT_INITIAL.md)** | Audit de code V0 et dette technique. |

---

## 🛠 API Reference

### 1. Créer une politique (`POST /policies`)
Définit un quota pour un tenant.

```bash
curl -X POST http://localhost:8080/policies \
  -H "Content-Type: application/json" \
  -d '{
    "tenantId": "client-A",
    "scope": "TENANT",
    "algorithm": "TOKEN_BUCKET",
    "limit": 100,
    "windowSeconds": 60,
    "burst": 20
  }'
```

### 2. Évaluer une requête (`POST /evaluate`)
Vérifie si une requête est autorisée.

```bash
curl -X POST http://localhost:8080/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "tenantId": "client-A",
    "route": "/api/v1/resource"
  }'
```

**Réponse :**
```json
{
  "allow": true,
  "reason": "",
  "remaining": 99,
  "reset": 1704481234
}
```
