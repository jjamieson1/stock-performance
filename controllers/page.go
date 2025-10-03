package controllers

import (
	"log"
	"net/http"
	"strings"
	"text/template"

	"github.com/bradfitz/gomemcache/memcache"
)

type Celestial struct {
	Cache *memcache.Client
}

func NewCelestialCache(cacheServer string) (error, *Celestial) {
	celestial := &Celestial{
		Cache: memcache.New(cacheServer),
	}
	return nil, celestial
}

func (c Celestial) Index(w http.ResponseWriter, r *http.Request) {
	menu, status, error := c.GetMenuItems()
	if error != nil {
		log.Printf("error getting menu items: %v", error)
		http.Error(w, "Failed to get menu items", status)
		return
	}

	for _, item := range menu.MenuItems {
		log.Printf("Description: %s, Order: %d, Name: %s", item.Description, item.Order, item.Name)

	}

	url := strings.Split(r.Host, "/")

	log.Printf("getting the tenant ID from the URL( %s )", url[0])
	tenantId := c.GetTenant(url[0])

	template, err := template.ParseFiles("templates/"+tenantId+"/index.html", "templates/"+tenantId+"/header.html", "templates/"+tenantId+"/footer.html")
	if err != nil {
		log.Fatalf("unable to find template: %v", err.Error())
	}

	data := map[string]string{
		"Title":   "Planner [Alpha]",
		"Heading": menu.MenuItems[0].Name,
		"Content": "Testing purpose only",
	}

	err = template.Execute(w, data)
	if err != nil {
		log.Fatalf("unable to execute template(s): %v", err.Error())
	}

}
