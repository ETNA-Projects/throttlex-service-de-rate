# Service Level Objectives (SLO) - ThrottleX

## 1. Objectifs de Niveau de Service (SLOs)

Nous définissons deux SLOs principaux pour garantir la qualité de service perçue par les utilisateurs (Tenants).

### SLO-1 : Disponibilité (Availability)
* **Définition** : Pourcentage de requêtes `/evaluate` réussies (Status 200, hors 5xx).
* **Objectif** : **99.9%** (sur une fenêtre glissante de 30 jours).
* **Budget d'erreur** : 43 minutes d'indisponibilité par mois.
* **Mesure** : `count(http_requests_total{status!~"5.."}) / count(http_requests_total)`

### SLO-2 : Latence (Performance)
* **Définition** : Pourcentage de requêtes `/evaluate` traitées en moins de **50ms**.
* **Objectif** : **99%** (p99 < 50ms).
* **Budget d'erreur** : 1% des requêtes peuvent être lentes.
* **Mesure** : `histogram_quantile(0.99, http_request_duration_seconds_bucket)`

## 2. Indicateurs de Niveau de Service (SLIs)

| Indicateur | Métrique Source | Seuil d'Alerte |
| :--- | :--- | :--- |
| **Erreurs Serveur** | Taux de réponses 5xx | > 1% pendant 5min |
| **Latence p99** | Durée de traitement | > 50ms pendant 5min |
| **Redis Health** | Connexion Redis | Down (Fail-open activé, mais alerte critique) |

## 3. Politique de Réaction

Si le budget d'erreur est consommé à > 80% :
1. **Gel des déploiements** : Arrêt des mises à jour non critiques.
2. **Priorité Stabilité** : L'équipe bascule sur l'optimisation (Sprint Performance) jusqu'à retour à la normale.
