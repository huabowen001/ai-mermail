package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	"github.com/tomwright/grace"
	"github.com/tomwright/mermaid-server/internal"
)

func main() {
	mermaid := flag.String("mermaid", "", "The full path to the mermaidcli executable.")
	puppeteer := flag.String("puppeteer", "", "Full path to optional puppeteer config.")
	allowAllOrigins := flag.Bool("allow-all-origins", false, "True to allow all request origins")
	dbPath := flag.String("db", "./data/users.db", "Path to user database file")
	flag.Parse()

	if *mermaid == "" {
		_, _ = fmt.Fprintf(os.Stderr, "Missing required argument `mermaid`\n")
		os.Exit(1)
	}

	// 确保数据库目录存在
	dbDir := filepath.Dir(*dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		log.Fatalf("Failed to create database directory: %v", err)
	}

	// 打开数据库连接用于图表存储
	db, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// 初始化图表存储
	storage, err := internal.NewDiagramStorage(db)
	if err != nil {
		log.Fatalf("Failed to initialize diagram storage: %v", err)
	}

	g := grace.Init(context.Background())

	cache := internal.NewDiagramCache()
	generator := internal.NewGenerator(cache, storage, *mermaid, *puppeteer)

	httpRunner := internal.NewHTTPRunner(generator, *allowAllOrigins, *dbPath, storage)
	cleanupRunner := internal.NewCleanupRunner(generator)

	g.Run(httpRunner)
	g.Run(cleanupRunner)

	log.Println("Server started. Diagrams are now stored in database.")
	g.Wait()
}
