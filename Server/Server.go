package Server

import (
	Api "PreProyecto2/Server/Api"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Telegram_menssages struct {
	name    string
	mensage string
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
	r.GET("/get_datos", Api.Get_Updates)
	r.POST("/send_mensages", Api.Get_Updates)
	r.Run(":7000")
}
