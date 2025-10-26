package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Luiz-Hen-Reis/gocrypto/internal/helpers"
	"github.com/Luiz-Hen-Reis/gocrypto/internal/utils"
	"github.com/gin-gonic/gin"
)

// ListPricesHandler godoc
// @Summary Retorna preços atuais de moedas específicas
// @Description Busca os preços atuais em USD e BRL das moedas informadas, com cache de 5 minutos.
// @Tags Prices
// @Accept  json
// @Produce  json
// @Param coins query []string true "Lista de IDs de moedas (ex: bitcoin,ethereum)"
// @Success 200 {object} models.PagedCoinsResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /prices [get]
func ListPricesHandler(ctx *gin.Context) {
	coinsIdsList := ctx.QueryArray("coins")
	if len(coinsIdsList) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nenhuma moeda informada"})
		return
	}

	ids := strings.Join(coinsIdsList, ",")

	cacheKey := fmt.Sprintf("prices_%v", ids)
	fmt.Printf("RETORNANDO O OBJETO CACHEADO %v\n", cacheKey)
	if cached, found := cacheClient.Get(cacheKey); found {
		helpers.SendSuccess(ctx, cached)
		return
	}

	url := fmt.Sprintf(
		"%s/simple/price?ids=%s&vs_currencies=usd,brl",
		baseUrl,
		ids,
	)

	var prices map[string]map[string]float64

	if err := utils.FetchJSON(url, &prices); err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	fmt.Printf("CACHEANDO O OBJETO %v\n ...", cacheKey)
	cacheClient.Set(cacheKey, prices, 5 * time.Minute)

	helpers.SendSuccess(ctx, prices)
}