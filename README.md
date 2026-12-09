# ⚽ FootDB - Time Series Database

![Tableau de bord FootDB](docs/footdb.jpg)

---


**FootDB** est une base de données de séries temporelles (TSDB) dédiée au football, développée en Go. Ce projet permet de suivre les statistiques d'un match en temps réel : vitesses, positions, possession, score, etc.

## 🎯 Status du Projet

- ✅ **Milestone 1** - Système de base complet
- ✅ **Milestone 2** - Fonctionnalités avancées (requêtes, agrégats, compression, persistence)

## 📋 Fonctionnalités

### Milestone 1 (Complet)
- ✅ Création de séries temporelles (POST /series)
- ✅ Insertion de points de données (POST /points)
- ✅ Sélection de données dans une fenêtre temporelle (GET /series/:name?from&to)
- ✅ Requêtes SQL simples (POST /query)
- ✅ Dashboard web interactif ultra-moderne
- ✅ Stockage en mémoire avec gestion de la concurrence
- ✅ Tests unitaires complets

### Milestone 2 (Complet) 🆕
- ✅ Requêtes SQL avancées avec opérateurs (<, >, =, <=, >=)
- ✅ Fonctions d'agrégation (AVG, MIN, MAX, SUM, COUNT)
- ✅ Compression delta-of-delta (Gorilla-style)
- ✅ Persistence sur disque avec BoltDB (NoSQL)
- ✅ Support complet int32/float32
- ✅ Backward compatibility M1

📖 **[Documentation complète Milestone 2 →](./MILESTONE2.md)**

## 🏗️ Architecture

```
tsdb-go/
├── cmd/
│   ├── server/main.go              # Point d'entrée du serveur
│   └── initdata/init.go            # Crée des données et les ajoute à la base
├── internal/
│   ├── api/
│   │   ├── router.go               # Configuration des routes
│   │   ├── handlers.go             # Handlers HTTP
│   │   ├── validate.go             # Validation des données
│   │   └── handlers_test.go        # Tests des handlers
│   ├── model/types.go              # Types de données
│   ├── query/
│   │   ├── minisql.go              # Parser SQL
│   │   ├── minisql_test.go         # Test du Parser
│   │   └── executor.go             # Exécuteur de requêtes
│   ├── storage/
│   │   ├── compression_test.go     # Test du compresseur
│   │   ├── compression.go          # Compression et formatage des données
│   │   ├── persistent.go           # Rendre la mémoire persistente (mémorisée, même après redémarrage)
│   │   ├── store.go                # Stocke les opérations supportées par le format de données
│   │   ├── value.go                # Vérifie la conformité du format de données (int32, int64, float32, float64)
│   │   ├── inmemory.go             # Stockage en mémoire
│   │   └── inmemory_test.go        # Tests du stockage
│   └── util/slice.go               # Utilitaires
├── go.mod                          # Dépendances Go
├── Makefile                        # Commandes de build
└── README.md                       # Documentation
```

## 🚀 Démarrage rapide

### Prérequis

- Go >= 1.22
- Make (optionnel mais recommandé)

### Installation et lancement

```bash
# 1. Installer les dépendances
make install

# 2. Lancer le serveur
make run

# Le serveur démarre sur http://localhost:8080
```

### Accès au Dashboard

Ouvrez votre navigateur à l'adresse : **http://localhost:8080**

Le dashboard vous permet de :
- Créer des séries
- Insérer des points
- Exécuter des requêtes SQL
- Visualiser les données en temps réel

## 📡 API REST

### 1. Créer une série

```bash
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "match1.PSG.mbappe.speed_kmh",
    "value_type": "float64"
  }'
```

**Types de valeurs supportés :** `float64`, `float32`, `int64`, `int32`

### 2. Insérer des points

```bash
curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.PSG.mbappe.speed_kmh",
    "points": [
      {"ts": 0, "value": 28.5},
      {"ts": 1, "value": 30.2},
      {"ts": 2, "value": 29.8},
      {"ts": 3, "value": 31.5}
    ]
  }'
```

### 3. Récupérer des données (Range Query)

```bash
curl 'http://localhost:8080/series/match1.PSG.mbappe.speed_kmh?from=0&to=2'
```

**Réponse :**
```json
{
  "series": "match1.PSG.mbappe.speed_kmh",
  "from": 0,
  "to": 2,
  "count": 3,
  "points": [
    {"ts": 0, "value": 28.5},
    {"ts": 1, "value": 30.2},
    {"ts": 2, "value": 29.8}
  ]
}
```

### 4. Exécuter une requête SQL

```bash
curl -X POST http://localhost:8080/query \
  -H 'Content-Type: application/json' \
  -d '{
    "sql": "SELECT * FROM match1.PSG.mbappe.speed_kmh WHERE time BETWEEN 0 AND 2"
  }'
```

**Réponse :**
```json
{
  "series": "match1.PSG.mbappe.speed_kmh",
  "points": [
    {"ts": 0, "value": 28.5},
    {"ts": 1, "value": 30.2},
    {"ts": 2, "value": 29.8}
  ],
  "count": 3
}
```

### 5. Lister toutes les séries

```bash
curl http://localhost:8080/series
```

### 6. Health Check

```bash
curl http://localhost:8080/health
```

## 🧪 Tests

### Lancer tous les tests

```bash
make test
```

### Tests avec couverture

```bash
make test-coverage
# Ouvre coverage.html pour voir le rapport
```

### Tests spécifiques

```bash
# Tests du stockage
go test -v ./internal/storage/

# Tests des handlers
go test -v ./internal/api/
```

## 🛠️ Commandes Makefile

| Commande | Description |
|----------|-------------|
| `make help` | Affiche l'aide |
| `make install` | Installe les dépendances |
| `make run` | Lance le serveur |
| `make build` | Compile le binaire |
| `make test` | Lance tous les tests |
| `make test-coverage` | Tests avec couverture |
| `make fmt` | Formate le code |
| `make vet` | Analyse statique du code |
| `make clean` | Nettoie les artifacts |
| `make dev` | Install + run |

## 📊 Exemples de séries Football

### Vitesse d'un joueur

```bash
# Créer la série
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{"name":"match1.PSG.mbappe.speed_kmh","value_type":"float64"}'

# Insérer des données de vitesse
curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.PSG.mbappe.speed_kmh",
    "points": [
      {"ts": 0, "value": 28.5},
      {"ts": 5, "value": 32.1},
      {"ts": 10, "value": 30.8},
      {"ts": 15, "value": 29.3}
    ]
  }'
```

### Possession de balle

```bash
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{"name":"match1.PSG.possession_pct","value_type":"float64"}'

curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.PSG.possession_pct",
    "points": [
      {"ts": 0, "value": 55.0},
      {"ts": 60, "value": 58.2},
      {"ts": 120, "value": 62.5}
    ]
  }'
```

### Score du match

```bash
curl -X POST http://localhost:8080/series \
  -H 'Content-Type: application/json' \
  -d '{"name":"match1.score.PSG","value_type":"int64"}'

curl -X POST http://localhost:8080/points \
  -H 'Content-Type: application/json' \
  -d '{
    "series": "match1.score.PSG",
    "points": [
      {"ts": 0, "value": 0},
      {"ts": 450, "value": 1},
      {"ts": 2700, "value": 2}
    ]
  }'
```

## 🔍 Format SQL Supporté

### Milestone 1 (Legacy)
```sql
SELECT * FROM <series_name> WHERE time BETWEEN <from> AND <to>
```

### Milestone 2 (Avancé) 🆕
```sql
-- Filtres avec opérateurs
SELECT * FROM <series> WHERE time > <value>
SELECT * FROM <series> WHERE value < <value>
SELECT * FROM <series> WHERE time > X AND value >= Y

-- Agrégations
SELECT AVG(value) FROM <series>
SELECT MAX(value) FROM <series> WHERE time > <value>
SELECT MIN(value) FROM <series>
SELECT COUNT(value) FROM <series>
SELECT SUM(value) FROM <series>
```

**Exemples M2 :**
```sql
-- Vitesse moyenne de Mbappé
SELECT AVG(value) FROM match1.PSG.mbappe.speed_kmh

-- Moments où il dépassait 30 km/h
SELECT * FROM match1.PSG.mbappe.speed_kmh WHERE value > 30

-- Vitesse max dans les 10 premières minutes
SELECT MAX(value) FROM match1.PSG.mbappe.speed_kmh WHERE time < 600
```

## 🏗️ Fonctionnalités techniques

### Stockage en mémoire (InMemoryStore)

- **Structure :** `map[string][]Point` triée par timestamp
- **Concurrence :** Sécurisé avec `sync.RWMutex`
- **Complexité :**
  - Insertion : O(n log n) (tri après insertion)
  - Recherche par intervalle : O(log n) (recherche binaire)

### Fonctions CRUD

- `CreateSeries(name, valueType)` - Créer une série
- `InsertPoints(name, points)` - Insérer des points (auto-triés)
- `SelectRange(name, from, to)` - Sélectionner par intervalle
- `GetSeries(name)` - Récupérer une série complète
- `ListSeries()` - Lister toutes les séries
- `DeleteSeries(name)` - Supprimer une série

## 🎨 Dashboard Web

Le dashboard inclut :
- 📊 Statistiques en temps réel (nombre de séries, points)
- 📝 Interface pour créer des séries
- ➕ Formulaire d'insertion de points
- 🔍 Exécution de requêtes SQL
- 🔄 Rafraîchissement automatique

## 🧩 Structure de données

### Point
```go
type Point struct {
    Timestamp int64   `json:"ts"`    // Timestamp Unix (64 bits)
    Value     float64 `json:"value"` // Valeur numérique
}
```

### Series
```go
type Series struct {
    Name      string  `json:"name"`       // Nom de la série
    ValueType string  `json:"value_type"` // Type: float64, int64, etc.
    Points    []Point `json:"points"`     // Points triés par timestamp
}
```

## 🔐 Convention de nommage

Les séries suivent généralement le format :
```
<match>.<equipe>.<joueur>.<metrique>
```

**Exemples :**
- `match1.PSG.mbappe.speed_kmh`
- `match1.PSG.neymar.distance_m`
- `match1.PSG.possession_pct`
- `match1.score.PSG`

## 📈 Roadmap - Milestones suivants

### Milestone 2
- Requêtes avec restrictions sur les valeurs (<, >, =)
- Fonctions d'agrégation (AVG, MIN, MAX)
- Compression delta-of-delta
- Support des types int32/float32
- Persistence sur disque

### Milestone 3+
- Clustering et réplication
- Optimisations de performance
- Dashboard avancé avec graphiques
- Support de requêtes complexes

## 🐛 Debugging

### Logs détaillés
```bash
GIN_MODE=debug make run
```

### Changer le port
```bash
PORT=3000 make run
```

## 👥 Auteurs

Projet FootDB :
- BACK Raphaël
- BASLAM Adam
- BRUYERE Baptiste
- KRAIEM Willem
- TARNET Julien
- ULRICH Clément
- VERCHERE Ruben

---

**Pour toute question ou problème, consultez les logs du serveur ou créez une issue sur le dépôt Git.**
