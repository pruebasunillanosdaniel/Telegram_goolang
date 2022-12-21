package Api

import (
	"PreProyecto2/Telegram"
	"PreProyecto2/utilidadedaes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

func cORSMiddleware(w http.ResponseWriter, r *http.Request) (resp http.ResponseWriter, err error) {

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT")
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "OPTIONS" {

		return nil, errors.New("OPTION DETECT")
	}

	return w, nil

}

func Get_Updates(w http.ResponseWriter, r *http.Request) {
	w, err := cORSMiddleware(w, r)
	if err != nil {
		Est := utilidadedaes.State{Ok: "ERROR", Data: err}
		d, _ := json.Marshal(Est)
		w.WriteHeader(404)
		w.Write(d)
		log.Panicln("Convesion CORS Incorrecta")
	}
	temp, er := Telegram.Get_data("getUpdates")
	if er != nil {
		log.Println("----ERROR-----")
		log.Println(er)
		w.WriteHeader(500)
		w.Write([]byte("no disponible"))
		log.Panicln("Critic Error in Telegram Api")
	}
	mensajes := temp.([]interface{})

	var datos = make(map[int]string)
	for k, v := range mensajes {
		message := (v.(map[string]interface{}))["message"].(map[string]interface{})

		if _, ex := message["document"]; ex {
			datos[k] = "es documento"
			Telegram.Get_file_direct(message, utilidadedaes.Document)
		} else if _, ex := message["video"]; ex {
			datos[k] = "es video"
			Telegram.Get_file_direct(message, utilidadedaes.Video)

		} else if _, ex := message["photo"]; ex {
			datos[k] = "es photo"
			Telegram.Get_file_direct(message, utilidadedaes.Photo)

		} else if _, ex := message["text"]; ex {
			datos[k] = "es text"
		}
	}
	Est := utilidadedaes.State{Ok: "OK", Data: datos}
	d, _ := json.Marshal(Est)
	w.WriteHeader(200)
	w.Write(d)
}

func Get_Messanges(w http.ResponseWriter, r *http.Request) {
	var datos interface{}
	fmt.Println(datos)
}
