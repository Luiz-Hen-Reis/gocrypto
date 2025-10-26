package main

import "github.com/Luiz-Hen-Reis/gocrypto/internal/router"

// @title GoCrypto API
// @version 1.0
// @description API simples que consome dados de criptomoedas da CoinGecko
// @host localhost:8080
// @BasePath /api/v1
func main() {

	router.Initialize()
}