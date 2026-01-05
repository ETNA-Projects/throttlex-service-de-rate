# IDV‑AQL5 – Qualité du code (5A) — Projet « ThrottleX : Rate Limiting & Quotas »

## Modalités

| Type         | Description                                                                                                                                                                                                 |
|--------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Projet**   | Conception d’un service de rate limiting & quotas multi-tenant autour d’un contexte d’API d’inférence (jeu de fichiers fourni).                                                                          |
| **Correction** | Soutenance finale (unique) — validation des étapes lors de la soutenance.                                                                                                                                   |
| **Durée**    | ≈ 44 h / étudiant (travail en autonomie) — 4 runs.                                                                                                                                          |
| **Effectif** | Groupe de 4.                                                                                                                                                                                               |
| **Environnement** | Poste étudiant (Windows / macOS / Linux), conteneurs optionnels ; Git (GitLab) ; CI recommandée : GitLab CI ; outillage libre.                                                                              |
| **Dépôt**    | [https://rendu-git.etna-alternance.net/module-10176/activity-54039/group-1067324](https://rendu-git.etna-alternance.net/module-10176/activity-54039/group-1067324)                                             |

---

## Contexte du projet « ThrottleX »

Vous êtes l’équipe Plateforme d’un éditeur SaaS. Votre mission : concevoir et livrer un service d’API **Rate Limiting & Quotas multi-tenant** permettant de définir des politiques (ex. 100 req/10s, 1000 req/min, burst), d’évaluer en temps réel si une requête est autorisée ou bloquée, et de mesurer l’efficacité (latence p95/p99, throughput). Le projet met l’accent sur l’analyse d’architecture, l’audit, les tests, l’observabilité et l’industrialisation (CI/CD, sécurité, SBOM).

Un jeu de fichiers contextualisant est fourni :
- Contrat OpenAPI du rate limiter,
- Contrat OpenAPI d’une API démonstration d’inférence,
- Jeu de tenants & offres (Free/Pro/Enterprise),
- Script de charge (k6),
- Checklist CI.

---

## Périmètre fonctionnel minimal

- **Gestion de politiques** : créer/lire/mettre à jour/supprimer une règle par `tenantId` et éventuellement par route (limite, fenêtre, burst, TTL, algo).
- **Évaluation** : endpoint `{tenantId, route}` → réponse `allow=true|false` + compteurs (ex. en-têtes `X-RateLimit-*`).
- **Authentification** : API key ou SessionID (les deux sont pertinents selon vos choix).
- **Observabilité** : logs structurés et métriques (autorisé/bloqué, erreurs, p95/p99).
- **Doc d’API** : OpenAPI lisible par un tiers.

---

## Options d’architecture à comparer et justifier

| Option | Description                                                                                                                                                                                                 | Atouts / Risques                                                                                                                                                                                                 |
|--------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **A**  | Stateless + KV partagé (magasin clé/valeur distribué pour compteurs avec TTL & opérations atomiques).                                                                                                   | Atouts : scalabilité/HA. Risques : latence réseau, coût/complexité.                                                                                                                                             |
| **B**  | In-memory + sticky sessions (répartition/partitionnement, réplication éventuelle).                                                                                                                          | Atouts : latence minimale, coût faible. Risques : cohérence, bascule/incident.                                                                                                                                     |

La décision est argumentée via **matrice de choix** (coûts, ressources, vitesse de déploiement, sécurité, maintenabilité 3–5 ans, risques) et **note d’arbitrage (ADR)**.

---

## Étapes du projet

### Étape 1 : Cadrage & architecture comparée

**Objectifs :**
- Formuler les exigences (fonctionnelles & non fonctionnelles) et les métriques cibles (p95/p99, throughput, taux de blocage acceptable).
- Produire une comparaison A/B d’architectures avec matrice de décision et ADR de choix.
- Définir la qualité logicielle via : Politique de tests → Stratégie de test → Plan de test.
- Définir le plan de bench (scénarios, protocole, métriques) et la stratégie CI/CD.

**À produire :**
- Matrice + ADR-001, OpenAPI brouillon, Politique/Stratégie/Plan de test, plan de bench, diagrammes d’architecture (système/conteneurs).

---

### Étape 2 : V0 du service ThrottleX & Audit initial

**Objectifs :**
- V0 ThrottleX : endpoints minimaux `/policies` (création/lecture) et `/evaluate` (évaluation simple) conformes à l’OpenAPI fourni ; logs/métriques ébauchés ; CI skeleton câblé.
- Réaliser un audit : dette, dépendances/EOL, vulnérabilités, hotspots de performance/complexité.
- Établir un plan d’amélioration pluriannuel (3–5 ans).

**À produire :**
- Code V0 exécutable localement, rapport d’audit (2–4 p), roadmap.

---

### Étape 3 : Logique fonctionnelle & tests de propriétés

**Objectifs :**
- Implémenter au moins un algorithme (ex. sliding window ou token bucket) ; en option, un second pour comparaison.
- Garantir la sécurité concurrente (pas de dépassement de quotas) et la robustesse (idempotence, horloges).
- Mettre en place des tests de propriétés (ex. « jamais autoriser > N requêtes dans la fenêtre »).

**À produire :**
- Code logique + batterie de tests multi-niveaux ; tableau de couverture (objectif ≥ 80 % sur le domaine), artefacts de tests.

---

### Étape 4 : Benchmarks & optimisation

**Objectifs :**
- Exécuter des benchmarks mono-client et multi-clients ; mesurer latence p95/p99 et throughput.
- Optimiser (cache, contention, I/O, structures de données) et documenter les gains.
- Préparer des graphes et un récit de performance.

**À produire :**
- Scripts de bench + résultats documentés (tableaux/graphes), analyse des goulots et des arbitrages.

---

### Étape 5 : Industrialisation (CI/CD, sécurité, observabilité, SBOM)

**Objectifs :**
- CI/CD avec quality gates : lint, tests + couverture (objectif ≥ 80 %), analyse statique (SAST), audit des dépendances (SCA), SBOM générée, image livrable, release versionnée.
- Observabilité : métriques (autorisé/bloqué, erreurs, p95/p99), logs structurés ; alertes de base.
- Runbook & SLO : exploitation, rollback, seuils et budget d’erreur.

**À produire :**
- Pipeline bloquant, SBOM, runbook, SLO ; journal de release et éléments d’observabilité.

---

### Étape 6 : Documentation & soutenance

**Objectifs :**
- Docs d’architecture (diagrammes système/conteneurs) et ADRs (3–5 décisions clés).
- API finalisée + guide d’intégration pour un client fictif.
- Soutenance (25 min/groupe) : démo, résultats avant/après, arbitrages, limites & suites.

**À produire :**
- Rapport final (10–15 p) + synthèse d’activité (4–6 p), slides de démo, lien CI et instructions de run locales.

---

## Rythme du module

- Workshop de lancement (présentiel pendant le séminaire ou semaine de démarrage).
- Office hour collective (2 h, en deux demi-groupes).
- Suivi : 20 min / groupe (revue factuelle des gates & premiers chiffres).
- Soutenance : 25 min / groupe.

---

## Garde-fous & éthique

- Charge locale et contrôlée : pas d’attaques externes, pas de tests dirigés vers des tiers.
- Sécurité des secrets : pas de secrets en clair dans le dépôt.
- Respect des licences & sources.
- Sobriété & empreinte.
- Conformité & données.
- Fairness : limiter le bruit de voisinage (équité multi-tenants).

---

## Livrables attendus (pour la soutenance)

- Code et tests (avec couverture) ; scripts de bench et résultats avant/après ; pipeline CI ; SBOM.
- Documents : matrice de décision, ADRs, OpenAPI, runbook, SLO, rapport final & synthèse, slides.
- Exécution : instructions de run locales + lien CI ; démonstration des quality gates (une régression bloquée).

---

## Glossaire

| Acronyme | Définition                                                                                                                                                                                                 |
|----------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| ADR      | Architecture Decision Record : note brève consignant une décision d’architecture et ses conséquences.                                                                                                   |
| SBOM     | Software Bill of Materials : inventaire des dépendances d’un logiciel (format ex. CycloneDX).                                                                                                               |
| SLO      | Service Level Objective : objectif chiffré de qualité de service (ex. p95 < 50 ms), avec budget d’erreur associé.                                                                                          |
| SAST     | Static Application Security Testing : analyse de code statique pour détecter des vulnérabilités.                                                                                                           |
| SCA      | Software Composition Analysis : analyse des dépendances tierces (CVE connues, versions EOL).                                                                                                             |
| p95/p99  | 95e/99e percentile — 95 % / 99 % des requêtes sont plus rapides que ce temps.                                                                                                                 |
| TTL      | Time To Live : durée de vie d’un objet (expiration automatique).                                                                                                                                           |
| Sticky session | Stratégie où un même client est routé toujours vers le même nœud/instance.                                                                                                                                 |
