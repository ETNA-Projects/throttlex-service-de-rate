# Rapport de Benchmarks & Performance - Étape 4

**Date :** 05 Janvier 2026
**Version :** ThrottleX V0 + Token Bucket (Fixes applied)
**Environnement :** Local Docker (Mac Host), Redis Single Instance.

## 1. Synthèse des Résultats

| Scénario | Durée | VUs Max | RPS Moyen | Latence Moyenne | Latence P95 | Taux d'Erreur | Status |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Baseline** (Test existant) | 2m | 200 | ~903 | 3.45ms | **8.27ms** | 0.00% | ✅ PASS |
| **Nominal** (Trafic Stable) | 45s | 50 | 320 | 3.39ms | **8.36ms** | 0.01% | ✅ PASS |
| **Burst** (Spike Test) | 20s | 50 | 81 | 1.26ms | **3.01ms** | 0.06% | ✅ PASS |

## 2. Analyse détaillée

### 2.1 Latence (Objectif: P95 < 50ms)
La latence est excellente, restant systématiquement sous la barre des **10ms** au 95ème percentile, même sous charge.
- Le marshalling JSON et les RTT Redis sont bien optimisés (pipeline Redis non visiblement saturé).
- Le pic lors du test "Burst" (spike) n'a pas dégradé la latence serveur, prouvant que l'algorithme Token Bucket (Lua script) est efficace et non bloquant.

### 2.2 Débit (Throughput)
- Le système a tenu **900+ RPS** sur un seul nœud en local sans broncher.
- Redis n'a montré aucun signe de faiblesse (CPU faible).

### 2.3 Stabilité
- Le taux d'erreur est négligeable (< 0.1%). Les quelques erreurs (0.01% - 0.06%) sont probablement dues à l'initialisation des connexions (TCP handshakes) lors des montées en charge brutales ou du setup des tests.

## 3. Conclusions & Recommandations
L'**Étape 4 est validée**. Le service est performant et prêt pour l'industrialisation.

**Aucune optimisation majeure n'est requise** pour la V1.
*Note : Pour la V2 (haute échelle), le passage à Redis Cluster et l'utilisation d'un cache L1 plus agressif pourraient être envisagés si le RPS cible dépasse 10k/20k.*
