package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Luiz-Hen-Reis/gocrypto/internal/helpers"
	"github.com/Luiz-Hen-Reis/gocrypto/internal/models"
	"github.com/Luiz-Hen-Reis/gocrypto/internal/utils"
	"github.com/gin-gonic/gin"
)

// GetCoinByIdHandler godoc
// @Summary Retorna informações detalhadas de uma moeda específica
// @Description Busca informações completas de uma moeda (id, nome, símbolo, imagem e preços em USD) a partir do CoinGecko.
// @Tags Coins
// @Accept  json
// @Produce  json
// @Param   coinId path string true "ID da moeda (ex: bitcoin, ethereum)"
// @Success 200 {object} models.SuccessResponse{data=models.Coin}
// @Failure 500 {object} models.ErrorResponse
// @Router /coins/{coinId} [get]
func GetCoinByIdHandler(ctx *gin.Context) {
	coinId := ctx.Param("coinId")

	url := fmt.Sprintf(
		"%s/coins/%s",
		baseUrl,
		coinId,
	)
	cacheKey := fmt.Sprintf("coin_%v", coinId)
	if cached, found := cacheClient.Get(cacheKey); found {
		fmt.Printf("RETORNANDO O OBJETO CACHEADO %v\n", cacheKey)
		helpers.SendSuccess(ctx, cached)
		return
	}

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
		helpers.SendError(ctx, http.StatusInternalServerError, err.Error())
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

	fmt.Printf("CACHEANDO O OBJETO %v\n ...", cacheKey)
	cacheClient.Set(cacheKey, coin, 5 * time.Minute)

	helpers.SendSuccess(ctx, coin)
}