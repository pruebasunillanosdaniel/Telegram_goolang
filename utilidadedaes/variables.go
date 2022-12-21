package utilidadedaes

import (
	"os"
)

const API_TELEGRAM string = "https://api.telegram.org/"
const Token string = "bot1828179482:AAEvMIc6v8vhJYZtFJanNOj2mifHcv_wRj4"
const Database_file string = "./database.db"

var Path = func() string {
	p, _ := os.Getwd()
	return p
}
