package services

import (
	"fmt"
	"net/http"
)

func buscaCep(cep string) (response *http.Response, err error) {
	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep)
	fmt.Println(url)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	return resp, nil
}
