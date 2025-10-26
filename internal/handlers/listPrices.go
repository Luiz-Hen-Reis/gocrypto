package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/Luiz-Hen-Reis/gocrypto/internal/helpers"
	"github.com/Luiz-Hen-Reis/gocrypto/internal/utils"
	"github.com/gin-gonic/gin"
)

func ListPricesHandler(ctx *gin.Context) {
	coinsIdsList := ctx.QueryArray("coins")
	if len(coinsIdsList) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nenhuma moeda informada"})
		return
	}

	ids := strings.Join(coinsIdsList, ",")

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

	helpers.SendSuccess(ctx, prices)
}