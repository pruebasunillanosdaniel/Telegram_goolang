package Server

import (
	Api "PreProyecto2/Server/Api"
	"PreProyecto2/utilidadedaes"
	"fmt"
	"log"
	"net/http"
)

func Iniciar() {
	fs := http.FileServer(http.Dir(utilidadedaes.Path() + "/Server/Static_Files/assert")) //varios archivos
	http.Handle("/Templetes/", http.StripPrefix("/Templetes/", fs))
	fmt.Println()
	http.HandleFunc("/", Api.Get_Updates)
	http.HandleFunc("/render_file", Api.Index)

	log.Println("Start server in port:", 7000)
	http.ListenAndServe("localhost:7000", nil)
	log.Println("Stop server in port:", 7000)

}
