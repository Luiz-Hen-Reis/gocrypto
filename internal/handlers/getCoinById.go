package handlers

import (
	"fmt"
	"net/http"

	"github.com/Luiz-Hen-Reis/gocrypto/internal/models"
	"github.com/Luiz-Hen-Reis/gocrypto/internal/utils"
	"github.com/gin-gonic/gin"
)


func GetCoinByIdHandler(ctx *gin.Context) {
	coinId := ctx.Param("coinId")

	url := fmt.Sprintf(
		"%s/coins/%s",
		baseUrl,
		coinId,
	)

	var raw struct {
		Id     string `json:"id"`
		Name   string `json:"name"`
		Symbol string `json:"symbol"`
		Image  struct {
			Large string `json:"large"`
		} `json:"image"`
		MarketData struct {
			CurrentPrice map[string]float64 `json:"current_price"`
			High24h      map[string]float64 `json:"high_24h"`
			Low24h       map[string]float64 `json:"low_24h"`
		} `json:"market_data"`
	}

	if err := utils.FetchJSON(url, &raw); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	coin := models.Coin{
		Id:           raw.Id,
		Name:         raw.Name,
		Symbol:       raw.Symbol,
		Image:        raw.Image.Large,
		CurrentPrice: raw.MarketData.CurrentPrice["usd"],
		High24h:      raw.MarketData.High24h["usd"],
		Low24h:       raw.MarketData.Low24h["usd"],
	}

	ctx.JSON(http.StatusOK, gin.H{"data": coin})

}