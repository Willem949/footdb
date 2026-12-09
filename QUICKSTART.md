  # ⚡ Quick Start - FootDB

Guide ultra-rapide pour démarrer avec FootDB en 2 minutes.

## 🚀 En 3 commandes

```bash
# 1. Installer les dépendances
make install

# 2. Lancer le serveur
make run

# 3. Ouvrir le dashboard
# Ouvrez http://localhost:8080 dans votre navigateur
```

## 📊 Premier test (Terminal 2)

Pendant que le serveur tourne, dans un nouveau terminal :

```bash
# Créer une série
curl -X POST http://localhost:8080/series \
  -H 'content-type: application/json' \
  -d '{"name":"match1.PSG.mbappe.speed_kmh","value_type":"float64"}'

# Insérer des points
curl -X POST http://localhost:8080/points \
  -H 'content-type: application/json' \
  -d '{"series":"match1.PSG.mbappe.speed_kmh","points":[{"ts":0,"value":28.5},{"ts":1,"value":30.2}]}'

# Récupérer les données
curl 'http://localhost:8080/series/match1.PSG.mbappe.speed_kmh?from=0&to=1'

# Requête SQL
curl -X POST http://localhost:8080/query \
  -H 'content-type: application/json' \
  -d '{"sql":"SELECT * FROM match1.PSG.mbappe.speed_kmh WHERE time BETWEEN 0 AND 1"}'
```

## ✅ Résultat attendu

Vous devriez voir :

```json
{
  "series": "match1.PSG.mbappe.speed_kmh",
  "points": [
    {"ts": 0, "value": 28.5},
    {"ts": 1, "value": 30.2}
  ],
  "count": 2
}
```

## 🎯 Prochaines étapes

1. ✅ Ouvrez le **dashboard** : http://localhost:8080
2. 📖 Lisez le **README.md** pour plus de détails
3. 🧪 Lancez les **tests** : `make test`
4. 💡 Consultez **EXAMPLES.md** pour plus d'exemples

## 🛠️ Commandes utiles

```bash
make test          # Lancer les tests
make build         # Compiler le binaire
make clean         # Nettoyer
make help          # Voir toutes les commandes
```

## 🏃 Script de démo complet

```bash
./test_api.sh      # Lance une démo complète avec données
```

---

**C'est tout !** Vous êtes prêt à utiliser FootDB. 🎉
