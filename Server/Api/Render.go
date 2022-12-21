package Api

import (
	"PreProyecto2/Telegram"
	"PreProyecto2/utilidadedaes"
	"net/http"
	"text/template"
)

func Index(w http.ResponseWriter, r *http.Request) {

	datos, err := template.ParseFiles(utilidadedaes.Path() + "/Server/Static_Files/index.html")
	if err != nil {
		w.WriteHeader(404)
		panic(err)
	} else {
		g, _ := Telegram.Get_data("getUpdates")
		datos.Execute(w, utilidadedaes.State{Ok: "OK", Data: g})
	}
}
