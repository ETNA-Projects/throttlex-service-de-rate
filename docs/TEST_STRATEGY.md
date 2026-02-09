# Stratégie de tests — ThrottleX

## 1. Politique de tests

### Objectifs

- **Couverture** : ≥ 80% sur le domaine (`internal/...`).
- **Fiabilité** : Aucun dépassement de quota démontrable sous charge concurrente.
- **Régression** : Tout bug corrigé est accompagné d'un test qui le reproduit.
- **CI** : La pipeline bloque si la couverture chute sous le seuil ou si un test échoue.

### Principes

- Tests automatisés à chaque commit (CI/CD).
- Les tests sont déterministes (pas de `time.Sleep` sans justification, seeding fixe).
- Les tests d'intégration nécessitant Redis sont skippés si Redis est indisponible (`t.Skip`).

---

## 2. Stratégie de test — Pyramide

```
         ╱  E2E / Charge  ╲        ← k6, scénarios burst/nominal
        ╱  Fonctionnels     ╲      ← tests/functional_test.go
       ╱  Intégration         ╲    ← repository/*_test.go (Redis réel)
      ╱  Unitaires (mocks)      ╲  ← handlers/*_test.go, middleware/*_test.go
     ╱  Propriétés               ╲ ← service/ratelimiter_test.go (invariants)
    ╱━━━━━━━━━━━━━━━━━━━━━━━━━━━━━╲
```

### Niveaux de tests

| Niveau          | Cible                 | Outil                  |          Mocks           |    Redis     | Exemples                                                                      |
| --------------- | --------------------- | ---------------------- | :----------------------: | :----------: | ----------------------------------------------------------------------------- |
| **Unitaire**    | Handlers, middleware  | `testing` + `httptest` | Oui (mocks service/repo) |     Non      | `TestHandler_CreatePolicy_Success`, `TestCreateAPIKey_BadRequest`             |
| **Propriété**   | Service (algorithmes) | `testing`              |           Non            | Oui (DB 15)  | `TestProperty_FixedWindow_NeverExceedsLimit`, `TestProperty_ConcurrentSafety` |
| **Intégration** | Repository            | `testing`              |           Non            | Oui (DB 14)  | `TestAPIKeyRepo_SaveAndGetByKey`, `TestPolicyRepo_GetByTenant`                |
| **Fonctionnel** | Stack HTTP complète   | `testing` + `httptest` |         Partiel          |  Optionnel   | `TestFunctional_RedisIntegration`, `TestFunctional_LargeRequest`              |
| **Charge**      | Performances          | k6                     |           Non            | Oui (Docker) | `throttlex_load_test.js`, `burst.js`, `nominal.js`                            |

---

## 3. Plan de test

### 3.1 Tests unitaires — Handlers

| ID  | Test                       | Entrée                                                    | Résultat attendu                               |
| --- | -------------------------- | --------------------------------------------------------- | ---------------------------------------------- |
| H01 | Créer une politique valide | JSON `{tenantId, scope, algorithm, limit, windowSeconds}` | 201 Created                                    |
| H02 | Créer avec JSON invalide   | `{invalid}`                                               | 400 Bad Request                                |
| H03 | Créer → erreur service     | Service retourne erreur                                   | 500 Internal Server Error                      |
| H04 | Lister les politiques      | tenantId en query                                         | 200 + tableau                                  |
| H05 | Lister → erreur service    | Service retourne erreur                                   | 500                                            |
| H06 | Évaluer une requête        | JSON `{tenantId, route}`                                  | 200 + `allow`, `remaining`, `limit`, `resetAt` |
| H07 | Évaluer JSON invalide      | `{bad}`                                                   | 400                                            |
| H08 | Évaluer → isolation tenant | tenantId ≠ clé API tenantId                               | 403 Forbidden                                  |
| H09 | Évaluer → admin bypass     | admin évalue pour un autre tenant                         | 200 OK                                         |
| H10 | Évaluer → erreur service   | Service retourne erreur                                   | 500                                            |
| H11 | Supprimer une politique    | tenantId + route query                                    | 200 OK                                         |
| H12 | Supprimer sans tenantId    | route seule                                               | 400                                            |
| H13 | Supprimer → erreur service | Service retourne erreur                                   | 500                                            |
| H14 | HEAD politique existante   | tenantId + route                                          | 200 (pas de body)                              |
| H15 | HEAD politique inexistante | tenantId + route inconnue                                 | 404                                            |

### 3.2 Tests unitaires — Middleware

| ID  | Test                     | Entrée               | Résultat attendu                             |
| --- | ------------------------ | -------------------- | -------------------------------------------- |
| M01 | Auth — header manquant   | Pas de `X-API-Key`   | 401 Unauthorized                             |
| M02 | Auth — clé invalide      | Clé inexistante      | 401                                          |
| M03 | Auth — clé tenant valide | Clé tenant existante | 200, contexte rempli                         |
| M04 | Auth — clé admin valide  | Clé admin existante  | 200, `role=admin`                            |
| M05 | RequireAdmin — non admin | `role=tenant`        | 403 Forbidden                                |
| M06 | RequireAdmin — admin     | `role=admin`         | 200 OK                                       |
| M07 | Logger — log structuré   | Requête GET          | Log JSON avec method, path, status, duration |
| M08 | Logger — tenant dans log | Requête authentifiée | Log contient tenantId                        |
| M09 | Metrics — compteur       | Requête HTTP         | `http_requests_total` incrémenté             |

### 3.3 Tests de propriétés — Algorithmes

| ID  | Propriété                  | Invariant                                                     |
| --- | -------------------------- | ------------------------------------------------------------- |
| P01 | Fixed Window — jamais > N  | `allowedCount` ≤ `policy.Limit` ∀ limites [1, 5, 10, 50, 100] |
| P02 | Token Bucket — burst ≤ cap | `allowedCount` ≤ `policy.Burst` en rafale instantanée         |
| P03 | Concurrence — pas de race  | `allowedCount` ≤ `limit` avec 20 goroutines × 10 req          |
| P04 | Token Bucket — refill      | Après épuisement + attente, tokens disponibles à nouveau      |

### 3.4 Tests d'intégration — Repository

| ID  | Test                      | Cible                         |
| --- | ------------------------- | ----------------------------- |
| R01 | APIKey Save + GetByKey    | Redis SET/GET avec JSON       |
| R02 | APIKey GetByKey not found | Redis miss → erreur           |
| R03 | APIKey Delete             | Redis DEL                     |
| R04 | APIKey Overwrite          | Mise à jour de clé existante  |
| R05 | Policy GetByTenant        | Redis HGETALL                 |
| R06 | Policy Delete route       | Redis HDEL champ spécifique   |
| R07 | Policy Delete global      | Redis HDEL champ `_global_`   |
| R08 | Policy fallback global    | Pas de route → retour global  |
| R09 | Policy Save avec TTL      | EXPIRE configuré              |
| R10 | Cache invalidation        | Entrées supprimées après Save |

### 3.5 Tests fonctionnels

| ID  | Test                 | Scénario                                                            |
| --- | -------------------- | ------------------------------------------------------------------- |
| F01 | Service statique     | GET /docs/test.html → 200, Content-Type correct                     |
| F02 | Connexion            | GET /health → 200                                                   |
| F03 | Grosse requête       | POST 5MB file → 200                                                 |
| F04 | Stack complète Redis | Créer politique + évaluer → allow=true, puis dépasser → allow=false |

### 3.6 Tests de charge (k6)

| ID  | Scénario | VUs | Durée | Seuil                    |
| --- | -------- | :-: | :---: | ------------------------ |
| K01 | Nominal  | 50  |  30s  | p95 < 50ms, erreurs < 1% |
| K02 | Burst    | 200 |  10s  | p99 < 100ms, pas de 500  |

---

## 4. Couverture actuelle

```
Packages couverts : internal/handlers, internal/middleware, internal/repository, internal/service
Couverture totale : 88.9% (objectif ≥ 80%)  ✅
```

| Package    | Couverture |
| ---------- | :--------: |
| handlers   |    ~95%    |
| middleware |    100%    |
| repository |    ~85%    |
| service    |    ~90%    |

---

## 5. Exécution

```bash
# Tous les tests (nécessite Redis sur localhost:6379)
go test ./internal/... ./tests/... -v -coverpkg=./internal/... -coverprofile=coverage.txt

# Tests unitaires seuls (pas de Redis)
go test ./internal/handlers/... ./internal/middleware/... -v

# Tests de charge
k6 run ThrottleX_Context_Kit/ThrottleX_Context_Kit/tests/k6/throttlex_load_test.js
```
