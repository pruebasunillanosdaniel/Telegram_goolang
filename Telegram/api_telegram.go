package Telegram

import (
	"PreProyecto2/CRUD"
	"PreProyecto2/utilidadedaes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
)

 

func Get_data(method string) (interface{}, error) {
	var API_TELEGRAM = utilidadedaes.API_TELEGRAM
	var Token = utilidadedaes.Token
	datos, er := http.Get(API_TELEGRAM + Token + "/" + method)
	if er != nil {
		log.Println(er)
		return nil, errors.New("datos en formato incorrecto")
	}
	defer datos.Body.Close()

	k, _ := io.ReadAll(datos.Body)
	var f map[string]interface{}
	json.Unmarshal(k, &f)
	if f["ok"] == false {
		return nil, errors.New("error en el servicio de Telegram")
	}
	return f["result"], nil
}

func Get_file_direct(Datos map[string]interface{}, tipo utilidadedaes.Tipo_telegram_file) error {
	var temp interface{}
	var get_info_File string = "getFile?file_id="
	var datos_document map[string]interface{}
	var file_id_telegram string = ""
	var file_name_telegram string = ""
	var ext string = ""
	if tipo == "photo" { // multiples archivos
		temp_arr := Datos[string(tipo)].([]interface{})
		j := len(temp_arr) - 1 //obtener la imagen con mayor peso
		datos_document = (temp_arr[j]).(map[string]interface{})
		file_id_telegram = datos_document["file_id"].(string)
		file_name_telegram = file_id_telegram
		ext = "jpg"
	} else {
		datos_document = Datos[string(tipo)].(map[string]interface{})
		file_id_telegram = datos_document["file_id"].(string)
		file_name_telegram = datos_document["file_name"].(string)
	}

	var datos_from map[string]interface{} = Datos["from"].(map[string]interface{})
	var datos_id_user = int(datos_from["id"].(float64))
	var API_TELEGRAM = utilidadedaes.API_TELEGRAM
	var Token = utilidadedaes.Token

	temp, err := Get_data(get_info_File + file_id_telegram)
	if err != nil {
		log.Fatalln(err)
	}
	get_file_info := temp.(map[string]interface{})
	get_file_info_path, _ := get_file_info["file_path"].(string)
	var path_file_download = API_TELEGRAM + "file/" + Token + "/" + get_file_info_path

	resp, err := http.Get(path_file_download)
	if err != nil {
		log.Println(err)
		return err
	}
	CRUD.Create_document(resp, datos_id_user, file_name_telegram, ext)
	return nil
}
