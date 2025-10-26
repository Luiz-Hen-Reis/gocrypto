package models

// representa um retorno bem-sucedido padrão (usado para documentar)
type SuccessResponse struct {
	Data interface{} `json:"data"`
}

// representa um retorno de erro padrão (usado para documentar)
type ErrorResponse struct {
	Error string `json:"error"`
}

// representa o retorno paginado de moedas (usado para documentar)
type PagedCoinsResponse struct {
	Page  int     `json:"page"`
	Limit int     `json:"limit"`
	Data  []Coin  `json:"data"`
}

// PricesResponse representa o retorno do endpoint /prices
type PricesResponse struct {
	Data ExamplePrices `json:"data"`
}

type ExamplePrices struct {
	Bitcoin  CurrencyPrice `json:"bitcoin"`
	Ethereum CurrencyPrice `json:"ethereum"`
}

type CurrencyPrice struct {
	USD float64 `json:"usd" example:"111571"`
	BRL float64 `json:"brl" example:"601300"`
}