package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Luiz-Hen-Reis/gocrypto/internal/helpers"
	"github.com/Luiz-Hen-Reis/gocrypto/internal/models"
	"github.com/Luiz-Hen-Reis/gocrypto/internal/utils"
	"github.com/gin-gonic/gin"
)


func ListCoinsHandler(ctx *gin.Context) {
	
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "10")
	
	page, err1 := strconv.Atoi(pageStr)
	limit, err2 := strconv.Atoi(limitStr)
	
	if err1 != nil || err2 != nil || page < 1 || limit < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parâmetros inválidos"})
    return
	}

	cacheKey := fmt.Sprintf("coins_%d_%d", page, limit)
	if cached, found := cacheClient.Get(cacheKey); found {
		fmt.Printf("RETORNANDO O OBJETO CACHEADO %v\n", cacheKey)
		ctx.JSON(http.StatusOK, gin.H{
		"page":  page,
		"limit": limit,
		"data":  cached,
	})
	return
	}

	url := fmt.Sprintf(
		"%s/coins/markets?vs_currency=usd&order=market_cap_desc&per_page=%d&page=%d&sparkline=false",
		baseUrl,
		limit,
		page,
	)

	var coins []models.Coin
	if err := utils.FetchJSON(url, &coins); err != nil {
		helpers.SendError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	fmt.Printf("CACHEANDO O OBJETO %v\n ...", cacheKey)
	cacheClient.Set(cacheKey, coins, 5 * time.Minute)

	ctx.JSON(http.StatusOK, gin.H{
		"page":  page,
		"limit": limit,
		"data":  coins,
	})
}