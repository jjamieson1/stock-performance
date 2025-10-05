package controllers

import (
	"log"

	"github.com/bradfitz/gomemcache/memcache"
)

func (c Celestial) GetTenant(url string) (tenantId string) {
	// ToDo: Replace this with a client call to a tenant service

	// Check if there is a valid cache
	tenantKey, err := c.AppCtx.Cache.Get(url)
	if err != nil {
		log.Printf("cache miss for tenant: %s", url)
		tenantId = "790169bc-4fd7-461d-bc23-6c189c9d64ca"
		err := c.AppCtx.Cache.Set(&memcache.Item{
			Key:        url,
			Value:      []byte(tenantId),
			Expiration: 3600, // Cache for 1 hour
		})
		if err != nil {
			log.Fatalf("unable to set cache for tenant: %v", err.Error())
		}
		log.Printf("cache set for tenant: %s with ID: %s", url, tenantId)

		return tenantId

	} else {
		log.Printf("cache hit for tenant: %s", tenantKey.Value)
		return string(tenantKey.Value)
	}

}
