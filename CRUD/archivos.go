package CRUD

import (
	"PreProyecto2/utilidadedaes"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
)

func Create_document(Archivo *http.Response, datos_id_user int, file_name_telegram string, ext string) error {
	utilidadedaes.Exist_dir(strconv.Itoa(datos_id_user))
	punto := ""
	if ext != "" {
		punto = "."
	}
	out, err := os.Create("./database/" + strconv.Itoa(datos_id_user) + "/" + file_name_telegram + punto + ext)

	if err != nil {
		log.Println(err)
		return err
	}
	defer out.Close()

	defer Archivo.Body.Close()
	i, err := io.Copy(out, Archivo.Body)
	if err != nil {
		log.Println(err, i)
		return err
	}
	return nil
}
func Exits_file(id_name int, id_file int) bool {
	directory := "./database/" + strconv.Itoa(id_name)
	_, err := os.Stat(directory + "/" + strconv.Itoa(id_file))
	if err == nil {
		return true
	}
	return false
}
