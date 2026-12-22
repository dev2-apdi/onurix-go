package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {

	params := url.Values{
		"client": {"AQUI_SU_CLIENT"},
		"key":    {"AQUI_SU_KEY"},
		"id":     {"AQUI_ID_DEL_ENVIO"}, // El primer "id" de la respuesta del envio. No es el "id" que esta dentro de "data"
		"limit":  {"50"},                // Mensajes por pagina, maximo 100
	}

	for {
		resp, err := http.Get("https://www.onurix.com/api/v1/messages-state?" + params.Encode())
		if err != nil {
			fmt.Println(err)
			return
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(string(body))

		var page struct {
			NextPage string `json:"next_page"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			fmt.Println(err)
			return
		}
		// Una pagina puede llegar vacia: solo next_page en null indica que no hay mas mensajes
		if page.NextPage == "" {
			return
		}
		params.Set("page", page.NextPage)
	}
}
