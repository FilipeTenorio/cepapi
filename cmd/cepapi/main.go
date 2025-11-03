package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/filipetenorio/cepapi/internal/services"
	"github.com/filipetenorio/cepapi/pkg/models"
)

func main() {
	text := "58410575"

	resp, err := services.BuscaCep(text)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var cep models.Cep
	if err := json.NewDecoder(resp.Body).Decode(&cep); err != nil {
		log.Fatal(err)
	}

	fmt.Println(cep)
}
