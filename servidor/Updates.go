package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	H "net/http"
)

func set_webhook() {
	var API_TELEGRAM string = "https://api.telegram.org/"
	var token string = "bot1828179482:AAEvMIc6v8vhJYZtFJanNOj2mifHcv_wRj4"
	var method string = "setWebhook"
	var URL string = ""
	datos, er := H.Get(API_TELEGRAM + token + "/" + method + "/" + URL)
	if er != nil {
		log.Println(er)
		//return nil, errors.New("Dato")
	}
	k, _ := ioutil.ReadAll(datos.Body)
	var f map[string]interface{}
	json.Unmarshal(k, &f)
	fmt.Println(f)
	//return f, nil
}

func main() {
	set_webhook()
}
