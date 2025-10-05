package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"

	"github.com/apex/log"
	"github.com/bradfitz/gomemcache/memcache"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jjamieson1/stock-performance/appcontext"
	"github.com/jjamieson1/stock-performance/controllers"
)

func main() {

	// Initialize application context
	db, err := NewDB()
	if err != nil {
		log.Errorf("failed to connect to database: %v", err)
		return
	}
	defer db.Close()

	appCtx := &appcontext.AppContext{
		DB:    db,
		Cache: NewCache("127.0.0.1:11211"),
	}

	// Serve static files
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	// Initialize controllers with app context
	celestial := controllers.NewCelestial(appCtx)
	http.HandleFunc("/", celestial.Index)

	// Start the server
	fmt.Println("Server started on port 8080")
	http.ListenAndServe(":8080", nil)
}

// NewDB initializes and returns a new database connection
func NewDB() (*sql.DB, error) {
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbName := os.Getenv("DB_NAME")

	connString := fmt.Sprintf("%s:%s@tcp(%s)/%s", dbUser, dbPassword, dbHost, dbName)
	db, err := sql.Open("mysql", connString)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

// NewCache initializes and returns a new memcache client
func NewCache(server string) *memcache.Client {
	return memcache.New(server)
}
