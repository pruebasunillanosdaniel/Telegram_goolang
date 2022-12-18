package main

import (
	"PreProyecto2/Telegram"
	"PreProyecto2/utilidadedaes"
	"fmt"
	"log"
	"net/http"
	H "net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Telegram_menssages struct {
	name    string
	mensage string
}

func main() {
	Iniciar()
	fmt.Println("hola")
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func Iniciar() {
	r := gin.Default()
	r.Use(cors.Default())
	r.GET("/", func(ctx *gin.Context) {
		http.Redirect(ctx.Writer, ctx.Request, "/get_datos", http.StatusOK)
	})
	r.GET("/get_datos", Get_Updates)
	r.POST("/send_mensages", Get_Updates)
	r.Run(":7000")
}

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
