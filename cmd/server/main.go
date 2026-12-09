package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"tsdb-go/internal/api"
	"tsdb-go/internal/storage"
)

const (
	defaultPort    = "8080"
	defaultDBPath  = "./footdb.db"
	storageMemory  = "memory"
	storagePersist = "persistent"
)

func main() {
	// Parse CLI flags
	storageModeFlag := flag.String("storage", "", "Storage mode: memory or persistent")
	dbPathFlag := flag.String("db-path", "", "Path to BoltDB file (persistent mode)")
	compressionFlag := flag.Bool("compression", false, "Enable compression in persistent mode")
	flag.Parse()

	// Print banner
	printBanner()

	// Resolve port
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// Resolve storage mode (default to persistent)
	storageMode := strings.ToLower(os.Getenv("STORAGE_MODE"))
	if storageMode == "" {
		storageMode = storagePersist
	}
	if *storageModeFlag != "" {
		storageMode = strings.ToLower(*storageModeFlag)
	}

	var (
		store         storage.Store
		persistent    *storage.PersistentStore
		err           error
		dbPath        = os.Getenv("DB_PATH")
		compressionON = strings.EqualFold(os.Getenv("COMPRESSION"), "true")
	)

	if *dbPathFlag != "" {
		dbPath = *dbPathFlag
	}
	if dbPath == "" {
		dbPath = defaultDBPath
	}

	if *compressionFlag {
		compressionON = true
	}

	switch storageMode {
	case storagePersist:
		log.Printf("Initializing persistent storage (path=%s, compression=%v)", dbPath, compressionON)
		persistent, err = storage.NewPersistentStore(dbPath, compressionON)
		if err != nil {
			log.Fatalf("Failed to initialize persistent store: %v", err)
		}
		store = persistent
		defer func() {
			if cerr := persistent.Close(); cerr != nil {
				log.Printf("warning: failed to close persistent store: %v", cerr)
			}
		}()
	default:
		if storageMode != storageMemory {
			log.Printf("warning: unknown storage mode '%s', falling back to memory", storageMode)
		}
		log.Println("Initializing in-memory storage")
		store = storage.NewInMemoryStore()
	}

	log.Println("Storage layer ready")

	// Setup router
	router := api.SetupRouter(store)
	log.Println("API routes configured")

	// Start server
	addr := ":" + port
	log.Printf("FootDB server starting on http://localhost%s\n", addr)
	log.Printf("Dashboard available at http://localhost%s/\n", addr)
	log.Printf("Health check at http://localhost%s/health\n", addr)
	log.Println("Press Ctrl+C to stop the server")

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func printBanner() {
	banner := `
╔═══════════════════════════════════════════════════╗
║                                                   ║
║              ⚽  FootDB - M1  ⚽                 ║
║                                                   ║
║   Time Series Database for Football Analytics    	║
║                                                   ║
╚═══════════════════════════════════════════════════╝
`
	fmt.Println(banner)
}
