package utils

import (
	"encoding/json"
	"fmt"
	"io"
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

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("erro ao ler corpo da resposta: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		var apiError struct {
			Error string `json:"error"`
		}

		 if err := json.Unmarshal(body, &apiError); err == nil && apiError.Error != "" {
        return fmt.Errorf("%s", apiError.Error)
    }

		return fmt.Errorf("resposta inesperada da API (%d): %s", resp.StatusCode, string(body))
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("erro ao decodificar JSON: %w", err)
	}

	return nil
}