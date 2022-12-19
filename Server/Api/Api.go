package Api

import (
	"PreProyecto2/Telegram"
	"PreProyecto2/utilidadedaes"
	"github.com/gin-gonic/gin"
	"log"
	H "net/http"
)

func Get_Updates(c *gin.Context) {
	temp, er := Telegram.Get_data("getUpdates")
	if er != nil {
		log.Println("----ERROR-----")
		log.Println(er)
		c.AbortWithError(H.StatusBadRequest, er)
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

	c.JSON(H.StatusAccepted, gin.H{"F": 1})
}

func Get_Messanges(c *gin.Context) {
	var datos interface{}
	c.BindJSON(&datos)
	c.JSON(H.StatusAccepted, gin.H{"SEND": datos})
}
