package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 8 * time.Second,
	}
}

func FetchJSON(url string, target interface{}) error {
	client := NewHTTPClient()

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("erro na requisicao GET: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("resposta inesperada da API: %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("erro ao decodificar JSON: %w", err)
	}

	return nil
}