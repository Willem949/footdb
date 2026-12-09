# 🚀 Exemples d'utilisation de FootDB

Ce document contient des exemples pratiques d'utilisation de l'API FootDB.

## 🏃 Démarrage rapide

```bash
# Terminal 1 : Démarrer le serveur
make run

# Terminal 2 : Exécuter les exemples ci-dessous
```

## 📊 Exemples Football

### 1. Tracking de la vitesse de Mbappé

```bash
# Créer la série
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "match1.PSG.mbappe.speed_kmh",
    "value_type": "float64"
  }'

# Insérer les données de vitesse
curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.PSG.mbappe.speed_kmh",
    "points": [
      {"ts": 0, "value": 28.5},
      {"ts": 5, "value": 32.1},
      {"ts": 10, "value": 30.8},
      {"ts": 15, "value": 29.3},
      {"ts": 20, "value": 33.2},
      {"ts": 25, "value": 31.7}
    ]
  }'

# Requête : vitesse entre 0 et 15 secondes
curl 'http://localhost:8080/series/match1.PSG.mbappe.speed_kmh?from=0&to=15'

# Requête SQL
curl -X POST http://localhost:8080/query \
  -H 'Content-Type: application/json' \
  -d '{
    "sql": "SELECT * FROM match1.PSG.mbappe.speed_kmh WHERE time BETWEEN 5 AND 15"
  }'
```

### 2. Tracking de la distance parcourue

```bash
# Créer la série
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "match1.PSG.neymar.distance_m",
    "value_type": "float64"
  }'

# Insérer les données (distance cumulative en mètres)
curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.PSG.neymar.distance_m",
    "points": [
      {"ts": 0, "value": 0.0},
      {"ts": 60, "value": 125.5},
      {"ts": 120, "value": 280.3},
      {"ts": 180, "value": 450.8},
      {"ts": 240, "value": 620.2},
      {"ts": 300, "value": 800.6}
    ]
  }'

# Requête : distance entre 60 et 240 secondes
curl 'http://localhost:8080/series/match1.PSG.neymar.distance_m?from=60&to=240'
```

### 3. Tracking de la possession

```bash
# Créer la série
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "match1.PSG.possession_pct",
    "value_type": "float64"
  }'

# Insérer les données (pourcentage de possession par minute)
curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.PSG.possession_pct",
    "points": [
      {"ts": 0, "value": 50.0},
      {"ts": 300, "value": 55.5},
      {"ts": 600, "value": 58.3},
      {"ts": 900, "value": 62.1},
      {"ts": 1200, "value": 59.8},
      {"ts": 1500, "value": 61.2}
    ]
  }'

# Requête SQL
curl -X POST http://localhost:8080/query \
  -H 'Content-Type: application/json' \
  -d '{
    "sql": "SELECT * FROM match1.PSG.possession_pct WHERE time BETWEEN 0 AND 1500"
  }'
```

### 4. Tracking du score

```bash
# Créer la série pour le score de PSG
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "match1.score.PSG",
    "value_type": "int64"
  }'

# Créer la série pour le score de l'adversaire
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "match1.score.OM",
    "value_type": "int64"
  }'

# Insérer les buts de PSG (timestamp = seconde du but)
curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.score.PSG",
    "points": [
      {"ts": 0, "value": 0},
      {"ts": 450, "value": 1},
      {"ts": 1280, "value": 2},
      {"ts": 2700, "value": 3}
    ]
  }'

# Insérer les buts de l'OM
curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.score.OM",
    "points": [
      {"ts": 0, "value": 0},
      {"ts": 780, "value": 1},
      {"ts": 3200, "value": 2}
    ]
  }'
```

### 5. Tracking de la fréquence cardiaque

```bash
# Créer la série
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "match1.PSG.mbappe.heart_rate_bpm",
    "value_type": "int64"
  }'

# Insérer les données (BPM par seconde)
curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.PSG.mbappe.heart_rate_bpm",
    "points": [
      {"ts": 0, "value": 85},
      {"ts": 10, "value": 120},
      {"ts": 20, "value": 155},
      {"ts": 30, "value": 172},
      {"ts": 40, "value": 165},
      {"ts": 50, "value": 140}
    ]
  }'
```

### 6. Tracking de la température du joueur

```bash
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "match1.PSG.mbappe.body_temp_celsius",
    "value_type": "float64"
  }'

curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.PSG.mbappe.body_temp_celsius",
    "points": [
      {"ts": 0, "value": 36.8},
      {"ts": 300, "value": 37.2},
      {"ts": 600, "value": 37.8},
      {"ts": 900, "value": 38.1}
    ]
  }'
```

## 🔍 Requêtes utiles

### Lister toutes les séries

```bash
curl http://localhost:8080/series
```

### Health check

```bash
curl http://localhost:8080/health
```

### Ouvrir le dashboard

```bash
open http://localhost:8080/
# ou
xdg-open http://localhost:8080/  # Linux
```

## 🧪 Script de test complet

Un script de test complet est disponible :

```bash
# Assurez-vous que le serveur tourne
./test_api.sh
```

## 📈 Scénario complet : Match PSG vs OM

```bash
# 1. Créer toutes les séries nécessaires
curl -X POST http://localhost:8080/series -H 'Content-Type: application/json' \
  -d '{"name":"match1.PSG.mbappe.speed_kmh","value_type":"float64"}'

curl -X POST http://localhost:8080/series -H 'Content-Type: application/json' \
  -d '{"name":"match1.PSG.neymar.speed_kmh","value_type":"float64"}'

curl -X POST http://localhost:8080/series -H 'Content-Type: application/json' \
  -d '{"name":"match1.PSG.possession_pct","value_type":"float64"}'

curl -X POST http://localhost:8080/series -H 'Content-Type: application/json' \
  -d '{"name":"match1.score.PSG","value_type":"int64"}'

# 2. Simuler les 10 premières minutes du match
curl -X POST http://localhost:8080/points -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.PSG.mbappe.speed_kmh",
    "points": [
      {"ts": 0, "value": 0.0},
      {"ts": 60, "value": 28.5},
      {"ts": 120, "value": 32.1},
      {"ts": 180, "value": 15.3},
      {"ts": 240, "value": 30.8},
      {"ts": 300, "value": 25.6},
      {"ts": 360, "value": 33.2},
      {"ts": 420, "value": 29.1},
      {"ts": 480, "value": 31.5},
      {"ts": 540, "value": 27.8},
      {"ts": 600, "value": 30.0}
    ]
  }'

# 3. Analyser les 5 premières minutes
curl -X POST http://localhost:8080/query -H 'Content-Type: application/json' \
  -d '{"sql":"SELECT * FROM match1.PSG.mbappe.speed_kmh WHERE time BETWEEN 0 AND 300"}'

# 4. Voir toutes les données disponibles
curl http://localhost:8080/series
```

## 💡 Conseils

1. **Timestamps** : Utilisez des timestamps Unix (secondes depuis epoch) ou des compteurs simples
2. **Nommage** : Suivez le pattern `match.team.player.metric` pour la cohérence
3. **Types** : Utilisez `float64` pour les valeurs continues, `int64` pour les compteurs
4. **Tri automatique** : Les points sont automatiquement triés par timestamp

## 🐛 Dépannage

### Erreur "series already exists"

```bash
# La série existe déjà, insérez simplement des points
curl -X POST http://localhost:8080/points -H 'Content-Type: application/json' \
  -d '{"series":"nom_serie","points":[{"ts":0,"value":1.0}]}'
```

### Erreur "series does not exist"

```bash
# Créez d'abord la série
curl -X POST http://localhost:8080/series -H 'Content-Type: application/json' \
  -d '{"name":"nom_serie","value_type":"float64"}'
```

## 📚 Ressources

- README principal : `README.md`
- Tests unitaires : `internal/*/`
- Code source : `cmd/` et `internal/`
