package models

type Coin struct {
	Id           string   `json:"id"`
	Name         string   `json:"name"`
	Symbol       string   `json:"symbol"`
	Image        string   `json:"image"`
	CurrentPrice float64  `json:"current_price"`
	High24h      float64  `json:"high_24h"`
	Low24h       float64  `json:"low_24h"`
}