package main

import (
	"inmemorycache/api/domain/value"
	"inmemorycache/database"
	"inmemorycache/utils/cache"
)

func main() {
	database.InitializeDB()
	cache.NewCacheList()

	router := value.Routes()
	router.Run(":8080")
}
