package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main() {

	url := "https://www.onurix.com/api/v1/whatsapp/send/no-template?key=AQUI_SU_SECRET_KEY&client=AQUI_SU_CLIENT_ID&phone-sender-id=AQUI_EL_ID_DEL_NUMERO_DE_TELEFONO_REMITENTE"
	method := "POST"

	payload := strings.NewReader(`{
    "phone": "AQUI_EL_TELEFONO_DESTINO",
    "message": {
        "type" : "text",
        "value": "AQUI_EL_MENSAJE"
    }
}`)

	// Para enviar un archivo, quite los comentarios de este bloque. Tipos: "image", "document", "video" o "audio".
	// - link: o "meta_media_id" con el ID de un archivo ya subido a Meta, nunca ambos
	// - filename: solo para "document", donde es obligatorio
	// - caption: opcional, hasta 1024 caracteres. No aplica a "audio"
	// payload = strings.NewReader(`{
	//     "phone": "AQUI_EL_TELEFONO_DESTINO",
	//     "message": {
	//         "type": "document",
	//         "value": {
	//             "link": "AQUI_URL_HTTPS_PUBLICA_DEL_ARCHIVO",
	//             "filename": "AQUI_NOMBRE_DEL_ARCHIVO.pdf",
	//             "caption": "AQUI_TEXTO_QUE_ACOMPANA_AL_ARCHIVO"
	//         }
	//     }
	// }`)

	client := &http.Client{}
	req, err := http.NewRequest(method, url, payload)

	if err != nil {
		fmt.Println(err)
		return
	}
	req.Header.Add("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(body))
}
