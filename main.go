package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type AddressResult struct {
	API     string
	Address any
	Error   error
}

func fetchAddress(ctx context.Context, api string, apiUrl string, cep string, ch chan<- AddressResult) {
	url := fmt.Sprintf(apiUrl, cep)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		ch <- AddressResult{
			API:   api,
			Error: err,
		}
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ch <- AddressResult{
			API:   api,
			Error: err,
		}
		return
	}
	defer resp.Body.Close()

	var data map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		ch <- AddressResult{
			API:   api,
			Error: err,
		}
		return
	}

	ch <- AddressResult{
		API:     api,
		Address: data,
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <cep>")
		return
	}

	cep := os.Args[1]

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	ch := make(chan AddressResult)

	go fetchAddress(ctx, "BrasilAPI", "https://brasilapi.com.br/api/cep/v1/%s", cep, ch)
	go fetchAddress(ctx, "ViaCEP", "http://viacep.com.br/ws/%s/json/", cep, ch)

	select {
	case result := <-ch:
		if result.Error != nil {
			fmt.Println(result.Error)
			return
		}

		fmt.Println(result.API)

		prettyJSON, _ := json.MarshalIndent(result.Address, "", "  ")
		fmt.Println(string(prettyJSON))
	case <-ctx.Done():
		fmt.Println("Timeout")
	}
}
