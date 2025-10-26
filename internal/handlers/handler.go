package handlers

import "github.com/Luiz-Hen-Reis/gocrypto/internal/cache"

const baseUrl = "https://api.coingecko.com/api/v3"

var (
	cacheClient cache.Cache
)

func InitializeHandlers() {
	cacheClient = *cache.NewCache()
}