package appcontext

import (
	"database/sql"

	"github.com/bradfitz/gomemcache/memcache"
)

type AppContext struct {
	DB    *sql.DB
	Cache *memcache.Client
}
