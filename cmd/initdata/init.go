package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"time"

	"tsdb-go/internal/model"
	"tsdb-go/internal/storage"
)

var ligue1Teams = []string{
	"PSG", "MAR", "LYO", "MON", "LIL", "REN", "NICE", "TOU",
	"LENS", "STR", "BREST", "REIM", "MTP", "ANG", "AUX", "CLERM",
	"METZ", "TRO",
}

var teamPlayers = map[string][]string{
	"PSG": {
		"mbappe", "messi", "donnarumma", "marquinhos", "hakimi",
		"ramos", "vitinha", "ruiz", "emery", "paredes",
		"sliti", "leverkuseninho", "mendes",
	},
	"MAR": {
		"payet", "gerson", "saliba", "nguendouzi", "lopez",
		"milik", "samba", "mendes", "oliveira", "under",
		"silva", "mbia", "car",
	},
	"LYO": {
		"lopes", "gusto", "lukeba", "denayer", "djalo",
		"paqueta", "ekambi", "lacazette", "tenas",
		"caqueret", "longa", "makengo",
	},
	"MON": {
		"yedder", "golovin", "badiashile", "falaye", "esposito",
		"disasi", "clinton", "grimaldo", "torrent",
		"girard", "fontaine", "davila",
	},
	"LIL": {
		"osimhen", "david", "yazici", "andre",
		"adelaide", "lenglet", "diaz", "magalhaes",
		"bamba", "botman", "isla", "addou",
	},
	"REN": {
		"doku", "camavinga", "arfa", "terrien", "mendy",
		"terrier", "till", "trippier", "tait",
		"lopes", "martin", "truffert",
	},
	"NICE": {
		"dolberg", "dolberg", "dolberg", "bard", "veron",
		"casse", "olivera", "ganago", "thicot", "luc",
		"clerc", "ramos",
	},
	"TOU": {
		"diakite", "ntcham", "blin", "lemar", "grandsir",
		"lopy", "clergeot", "saunier", "silva", "sanogo",
		"ben", "perraud",
	},
	"LENS": {
		"sotoca", "watkins", "dingome", "balde", "maignan",
		"frankowski", "sow", "doue", "mandanda", "doucoure",
		"clarke", "perez",
	},
	"STR": {
		"ngom", "diallo", "ndicka", "gilles", "sacha",
		"diarra", "koffi", "zohi", "sarr", "bernard",
		"bendje", "tl",
	},
	"BREST": {
		"sudriham", "perraud", "mendes", "mao", "perraud",
		"martin", "martin", "coste", "leon",
		"diallo", "grenet", "camara",
	},
	"REIM": {
		"score", "chavarria", "delaine", "cahuzac", "foket",
		"dostojevski", "ville", "pierre", "simon", "brun",
		"karim", "benoit",
	},
	"MTP": {
		"sissoko", "mollet", "delort", "gerard", "bonne",
		"savanier", "barbosa", "gouiri", "gabriel", "tab",
		"vincent", "mercier",
	},
	"ANG": {
		"traore", "manceau", "soumaoro", "manceau", "labo",
		"pierrick", "massadio", "mehdi", "yahia", "bamba",
		"florian", "goncalves",
	},
	"AUX": {
		"diallo", "kone", "monconduit", "lopy", "poha",
		"bessat", "khazri", "engera", "arpinon", "griez",
		"thauvin", "jeannot",
	},
	"CLERM": {
		"zoller", "luiz", "lodelin", "leroy", "osimhen",
		"mais", "fofana", "richard", "morini",
		"martel", "baheux", "martin",
	},
	"METZ": {
		"iyoko", "udeze", "bendik", "morsay", "sabatier",
		"farinez", "kamara", "pientka", "bonnet",
		"fofana", "villard", "moritz",
	},
	"TRO": {
		"ewing", "bouanga", "nyamsi", "diarra", "motta",
		"aouar", "traore", "george", "coulibaly",
		"kamara", "davies", "lemos",
	},
}

func randFloat(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

func randInt(min, max int) int {
	if max <= min {
		return min
	}
	return min + rand.Intn(max-min+1)
}

func main() {
	series := flag.Int("series", 30, "number of series to create")
	pps := flag.Int("pps", 50, "points per series")
	dbPath := flag.String("db", "./footdb.db", "path to BoltDB file")
	seed := flag.Int64("seed", time.Now().UnixNano(), "random seed")
	flag.Parse()

	rand.Seed(*seed)

	log.Printf("InitData: seeding %d series, %d points per series into %s (seed=%d)", *series, *pps, *dbPath, *seed)

	store, err := storage.NewPersistentStore(*dbPath, false)
	if err != nil {
		log.Fatalf("failed to open persistent store: %v", err)
	}
	defer store.Close()

	created := 0
	teamCount := len(ligue1Teams)

	metrics := []string{
		"speed_kmh",
		"possession_pct",
		"distance_m",
		"shots",
		"shots_on_target",
		"passes_attempted",
		"passes_completed",
		"tackles",
		"fouls",
		"yellow_cards",
		"red_cards",
		"dribbles",
		"interceptions",
	}

	// For realism, create series with structure: match<k>.<TEAM>.<player>.<metric>
	matchIdx := 1
	created = 0
	for i := 0; i < *series; i++ {
		team := ligue1Teams[i%teamCount]

		// pick a player for the team
		players, ok := teamPlayers[team]
		var player string
		if ok && len(players) > 0 {
			player = players[i%len(players)]
		} else {
			// generic player name
			player = fmt.Sprintf("player%d", (i%11)+1)
		}

		metric := metrics[i%len(metrics)]

		name := fmt.Sprintf("match%d.%s.%s.%s", matchIdx, team, player, metric)

		// increment match index every 15 matches to distribute series across matches
		if i%15 == 14 {
			matchIdx++
		}

		valueType := "float64"

		if err := store.CreateSeries(name, valueType); err != nil {
			log.Printf("warning: create series '%s' failed: %v", name, err)
		}

		pts := make([]model.Point, 0, *pps)
		for j := 0; j < *pps; j++ {
			var v float64
			switch metric {
			case "possession_pct":
				v = randFloat(30.0, 70.0)
			case "distance_m":
				v = randFloat(50.0, 150.0) * float64(j+1)
			case "speed_kmh":
				v = randFloat(18.0, 36.0)
			case "shots":
				v = float64(randInt(0, 3))
			case "shots_on_target":
				v = float64(randInt(0, 2))
			case "passes_attempted":
				v = float64(randInt(5, 80))
			case "passes_completed":
				v = float64(randInt(0, 75))
			case "tackles":
				v = float64(randInt(0, 5))
			case "fouls":
				v = float64(randInt(0, 3))
			case "yellow_cards":
				// rare per timestep
				if rand.Float64() < 0.02 {
					v = 1
				} else {
					v = 0
				}
			case "red_cards":
				if rand.Float64() < 0.005 {
					v = 1
				} else {
					v = 0
				}
			case "dribbles":
				v = float64(randInt(0, 6))
			case "interceptions":
				v = float64(randInt(0, 5))
			default:
				v = randFloat(0, 100)
			}

			// timestamp uniformly distributed between 0 and 90 (match minutes)
			timestamp := int64(randInt(0, 90))
			pts = append(pts, model.Point{Timestamp: timestamp, Value: v})
		}

		if err := store.InsertPoints(name, pts); err != nil {
			log.Printf("warning: insert points for '%s' failed: %v", name, err)
			i--
		} else {
			log.Printf("%d/%d: created series '%s' with %d points", created+1, *series, name, len(pts))
			created++
		}
	}

	log.Println("Time elapsed:", time.Since(time.Now().Add(-time.Duration(*series**pps)*time.Millisecond)))
	log.Printf("Seeding complete: %d series created", created)
}
