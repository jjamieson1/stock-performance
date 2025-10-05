package controllers

import (
	"encoding/json"
	"log"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/jjamieson1/celestial-sdk/clients"
	"github.com/jjamieson1/stock-performance/models"
)

// curl --include --request GET "https://cdn.contentful.com/spaces/4a3po8z17pft/environments/master/entries?access_token=C7DCfSfbqkrrnLRrkeCh26PElmS5Ti8Pk725VdRQ5Zw&content_type=menu"

func (c Celestial) GetMenuItems() (menu models.Menu, status int, err error) {

	menuBytes, err := c.AppCtx.Cache.Get("menu_items")
	if err == nil && menuBytes != nil {
		println("cache hit for menu items")
		if unmarshalErr := json.Unmarshal(menuBytes.Value, &menu); unmarshalErr == nil {
			status = 200
			return menu, status, nil
		}
	} else {
		println("cache miss for menu items, fetching from Contentful")
		var contentFulMenuItems models.ContentfulMenu
		status = 200

		url := "https://cdn.contentful.com/spaces/4a3po8z17pft/environments/master/entries?access_token=C7DCfSfbqkrrnLRrkeCh26PElmS5Ti8Pk725VdRQ5Zw&content_type=menu"
		method := "GET"

		body, status, err := clients.CallRestEndPoint(url, method, nil, nil)
		if err != nil {
			return menu, status, err
		}

		if err := json.Unmarshal(body, &contentFulMenuItems); err != nil {
			return menu, status, err
		}

		for _, item := range contentFulMenuItems.Items {
			menuItem := models.MenuItem{
				Name:        item.Fields.Name,
				Description: item.Fields.Description,
				Order:       item.Fields.Order,
			}
			menu.MenuItems = append(menu.MenuItems, menuItem)
		}

		menuBytes, marshalErr := json.Marshal(menu)
		if marshalErr != nil {
			return menu, status, marshalErr
		}

		err = c.AppCtx.Cache.Set(&memcache.Item{
			Key:        "menu_items",
			Value:      menuBytes,
			Expiration: 3600, // Cache for 1 hour
		})

		if err != nil {
			log.Fatalf("unable to set cache for tenant: %v", err.Error())
		}
		log.Printf("cache set for menu items with %d items", len(menu.MenuItems))
	}

	return menu, status, nil
}
