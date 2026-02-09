# ADR-002 : Choix des algorithmes de Rate Limiting

| Metadata   | Valeur                                 |
| :--------- | :------------------------------------- |
| **Titre**  | Choix des algorithmes de rate limiting |
| **Date**   | 06 Janvier 2026                        |
| **Statut** | Validé                                 |

## Contexte

Le service ThrottleX doit supporter au moins un algorithme de rate limiting. Nous avons évalué trois familles :

- **Fixed Window** (Sliding Window) : compteur par fenêtre fixe (ex. par minute).
- **Token Bucket** : seau à jetons avec remplissage progressif et burst autorisé.
- **Leaky Bucket** : file d'attente à débit constant.

## Décision

Nous implémentons **deux algorithmes** : **Fixed Window** et **Token Bucket**, sélectionnables par politique.

## Justification

### 1. Fixed Window — simplicité & prédictibilité

L'algorithme Fixed Window est simple (`INCR` + `EXPIRE` dans Redis) et permet de garantir un quota exact par fenêtre temporelle. Il est idéal pour les plans tarifaires classiques (100 req/min).

### 2. Token Bucket — gestion du burst

Token Bucket autorise un trafic en rafale (`burst`) tout en respectant un débit moyen. Cela correspond au besoin des tenants Enterprise qui tolèrent des pics courts (ex. batch d'inférence).

### 3. Atomicité via Lua

Les deux algorithmes sont implémentés en scripts Lua exécutés côté Redis. Cela garantit l'atomicité sans verrouillage applicatif et évite les race conditions sous charge concurrente.

### 4. Leaky Bucket — écarté

Le Leaky Bucket impose un lissage strict (file d'attente), ce qui ajoute de la latence. Inadapté à un service de rate limiting temps réel qui doit répondre en < 50ms.

## Conséquences

- **Positif** : Couverture de deux profils d'usage (quota fixe et burst), choix configurable par tenant/route.
- **Négatif** : Deux scripts Lua à maintenir et à tester.
- **Mitigation** : Tests de propriétés garantissant les invariants (jamais > N dans la fenêtre, jamais > Burst tokens instantanés).
