package utilidadedaes

import (
	"errors"
	"log"
	"os"
)

type Tipo_telegram_file string

const (
	Document Tipo_telegram_file = "document"
	Video                       = "video"
	Photo                       = "photo"
	Audio                       = "audio"
)

func Extensions(ext string) string {
	log.Println(ext, "_-------EXT")
	switch ext {
	case "application/pdf":
		return "pdf"
	case "application/docx":
		return "docx"
	case "video/mp4":
		return "mp4"
	case "photo":
		return "jpng"
	default:
		return ""
	}

}

func Exist_dir(name string) {
	var path string = "./database/" + name
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		err := os.Mkdir(path, os.ModePerm)
		if err != nil {
			log.Println("MKDIR:::::", err)
		}
	}
}
