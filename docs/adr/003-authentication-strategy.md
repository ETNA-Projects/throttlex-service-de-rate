# ADR-003 : Stratégie d'authentification par API Key

| Metadata   | Valeur                                   |
| :--------- | :--------------------------------------- |
| **Titre**  | Authentification des tenants par API Key |
| **Date**   | 08 Février 2026                          |
| **Statut** | Validé                                   |

## Contexte

Le service ThrottleX doit authentifier les requêtes entrantes. Deux options ont été envisagées :

- **Option A** : API Key dans le header `X-API-Key`, stockée en Redis.
- **Option B** : JWT / SessionID avec un Identity Provider externe.

## Décision

Nous avons retenu l'**Option A (API Key via Redis)**.

## Justification

### 1. Simplicité & performance

La vérification d'une API Key consiste en un `GET` Redis (< 1ms). Un JWT nécessiterait une validation cryptographique ou un appel réseau vers un IdP, ajoutant de la latence au chemin critique d'évaluation.

### 2. Cohérence avec l'infrastructure

Le service utilise déjà Redis comme datastore principal. Stocker les API Keys en Redis évite l'introduction d'une dépendance supplémentaire (base utilisateurs, LDAP, etc.).

### 3. Isolation multi-tenant

Chaque API Key est liée à un `tenantId` et un `role` (admin/tenant). Le middleware extrait ces informations et les injecte dans le contexte Gin, permettant aux handlers d'appliquer l'isolation (un tenant ne peut pas évaluer ou modifier les politiques d'un autre).

### 4. Rôles

- **admin** : accès complet (CRUD politiques, création de clés, évaluation pour tous les tenants).
- **tenant** : évaluation limitée à son propre `tenantId`, lecture de ses propres politiques.

## Conséquences

- **Positif** : Latence minimale, pas de dépendance externe, isolation native.
- **Négatif** : Pas de rotation automatique des clés, pas de protocole standard (OAuth2).
- **Mitigation** : Endpoint `POST /api-keys` pour créer de nouvelles clés (rotation manuelle). Évolution possible vers OAuth2 si besoin multi-organization.
