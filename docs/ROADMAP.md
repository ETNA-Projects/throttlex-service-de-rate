# Roadmap Projet & Vision - ThrottleX

**Période du module :** 10 Décembre 2025 – 12 Février 2026  
**Objectif :** Livrer un service de rate limiting complet, testé et industrialisé pour la soutenance.

---

## 📅 Planning d'Exécution (2 Mois)

Ce plan détaille les sprints pour valider les Étapes 3, 4, 5 et 6 avant la deadline.

### 🏁 Semaine 1-2 : Consolidation & Algorithmes (16 Déc - 29 Déc)
*Objectif : Valider l'Étape 3 (Logique Fonctionnelle)*
- [x] **V0 Opérationnelle :** Architecture Stateless + Redis, Fixed Window (Fait).
- [ ] **Algorithme Token Bucket :** Implémentation pour permettre le "Burst" (requis pour les offres Pro/Enterprise).
- [ ] **Tests de Propriétés :** Création de tests prouvant qu'on ne dépasse *jamais* la limite (fuzzing/property-based testing).
- [ ] **Documentation API :** Finaliser le Swagger (OpenAPI) avec les retours d'erreurs précis.

### 🚀 Semaine 3-4 : Performance & Benchmarks (30 Déc - 12 Jan)
*Objectif : Valider l'Étape 4 (Benchmarks)*
- [ ] **Campagne k6 :**
    - Scénario nominal (trafic stable).
    - Scénario de pointe (Spike test) pour valider le Burst.
    - Scénario d'endurance (Soak test).
- [ ] **Optimisation :**
    - Mesure P95/P99 avant/après optimisations.
    - Analyse de la consommation mémoire (Go pprof).
- [ ] **Rapport de Perf :** Graphes comparatifs (Latence vs Throughput).

### �️ Semaine 5-6 : Industrialisation & Sécurité (13 Jan - 26 Jan)
*Objectif : Valider l'Étape 5 (Industrialisation)*
- [ ] **CI/CD Pipeline :**
    - Linting (golangci-lint).
    - Tests Unitaires & Intégration automatisés.
    - Build Docker & Push Registry.
- [ ] **Sécurité (DevSecOps) :**
    - Scan de vulnérabilités (Trivy/Grype) : Génération SBOM.
    - Analyse statique (Gosec).
    - Authentification basique (API Key) pour les routes Admin.
- [ ] **Observalité :** Dashboard simple (Grafana/Prometheus ou logs structurés avancés).

### 🎓 Semaine 7-8 : Finalisation & Soutenance (27 Jan - 12 Fév)
*Objectif : Valider l'Étape 6 (Rendu Final)*
- [ ] **Runbook :** Documentation d'exploitation ("Comment relancer Redis ?", "Que faire si latence > 100ms ?").
- [ ] **Rapport Final :** Consolidation des ADRs, Audits et Benchmarks.
- [ ] **Support de présentation :** Slides pour la soutenance (25min).
- [ ] **Vidéo démo** (si demandée) ou préparation de la démo live.

---

## 🔮 Vision Produit "ThrottleX 2029" (Plan Pluriannuel)
Si le projet continuait après le module, voici les grandes phases d'évolution technique :

| Horizon | Focus | Fonctionnalités Clés |
| :--- | :--- | :--- |
| **An 1** | **Scalabilité** | Migration vers **Redis Cluster** (Sharding) pour supporter >100k RPS. Support gRPC interne. |
| **An 2** | **Distribué** | Déploiement **Multi-Région** avec synchronisation asynchrone des quotas (CRDTs). |
| **An 3+** | **Intelligence** | **Rate Limiting Adaptatif** (ML) : détection auto des attaques DDoS et ajustement dynamique des quotas. |

---

**État d'avancement actuel :** 🟢 En bonne voie (V0 livrée, Étape 3 entamée).

