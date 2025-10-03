package main

import (
	"fmt"
	"net/http"

	"github.com/bradfitz/gomemcache/memcache"

	"github.com/jjamieson1/stock-performance/controllers"
)

type App struct {
	Cache *memcache.Client
}

func main() {

	err, celestial := controllers.NewCelestialCache("127.0.0.1:11211")
	if err != nil {
		panic(fmt.Sprintf("Failed to initiate Celestial cache: %s", err.Error()))
	}

	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	http.HandleFunc("/", celestial.Index)

	fmt.Println("Server started on port 8080")
	http.ListenAndServe(":8080", nil)
}
