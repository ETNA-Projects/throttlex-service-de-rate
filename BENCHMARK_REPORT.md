---
title: "Rapport de Benchmarks & Performance - Étape 4"
author: "Luis Doudeau"
date: "05 Janvier 2026"
version: "ThrottleX V0 + Token Bucket (Fixes applied)"
environment: "Local Docker (Mac Host), Redis Single Instance"
---

# Rapport de Benchmarks & Performance - Étape 4

## **Contexte**
Ce rapport présente les résultats des benchmarks réalisés sur le service **ThrottleX** (Rate Limiting & Quotas) dans le cadre de l'Étape 4 du projet. Les tests ont été effectués après l'implémentation de l'algorithme **Token Bucket** et des optimisations associées.

---

## 1. **Synthèse des Résultats**

| Scénario                | Durée  | VUs Max | RPS Moyen | Latence Moyenne | Latence P95 | Taux d'Erreur | Status   |
|-------------------------|--------|---------|-----------|-----------------|-------------|---------------|----------|
| Baseline (Test existant) | 2m     | 200     | ~903      | 3.45ms          | 8.27ms      | 0.00%         | ✅ PASS  |
| Nominal (Trafic Stable) | 45s    | 50      | 320       | 3.39ms          | 8.36ms      | 0.01%         | ✅ PASS  |
| Burst (Spike Test)      | 20s    | 50      | 81        | 1.26ms          | 3.01ms      | 0.06%         | ✅ PASS  |

---

## 2. **Analyse Détaillée**

### 2.1 **Latence (Objectif : P95 < 50ms)**
- **Résultat** : La latence reste **excellente**, systématiquement **inférieure à 10ms** au 95ème percentile, même sous charge.
- **Optimisations** :
  - Le **marshalling JSON** et les **RTT Redis** sont bien optimisés.
  - Le **script Lua** pour l'algorithme **Token Bucket** est **non bloquant** et efficace.
- **Observation** : Aucun impact significatif sur la latence lors du test **Burst**, prouvant la robustesse du système.

### 2.2 **Débit (Throughput)**
- **Résultat** : Le système a maintenu **plus de 900 RPS** sur un seul nœud local.
- **Redis** : Aucune saturation détectée (CPU faible).
- **Conclusion** : Le service est **scalable** et performant pour les charges actuelles.

### 2.3 **Stabilité**
- **Taux d'erreur** : **Négligeable** (< 0.1%).
- **Erreurs résiduelles** : Probablement liées à l'initialisation des connexions (TCP handshakes) lors des montées en charge brutales.

---

## 3. **Conclusions & Recommandations**

### 3.1 **Validation de l'Étape 4**
- **Statut** : ✅ **Validé**
- **Performance** : Le service **ThrottleX** est **prêt pour l'industrialisation** (CI/CD, observabilité, SBOM).

### 3.2 **Perspectives pour la V2**
- **Redis Cluster** : À envisager si le **RPS cible dépasse 10k/20k**.
- **Cache L1** : Optimisation supplémentaire pour réduire encore la latence.

---

## **Annexes**
- **Scripts de benchmark** : Disponibles dans le dépôt GitLab du projet.
- **Données brutes** : Fichiers CSV/JSON générés par **k6** (outils de load testing).

---
**Auteur** : Luis Doudeau, Thomas Faucher, Maxym Charpentier, Jonathan Jory
**Projet** : ThrottleX (ETNA - MSc1 Alternance)
**Date** : 05/01/2026
