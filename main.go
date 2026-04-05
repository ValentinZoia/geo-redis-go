package main

import (
	"net/http"

	"github.com/ValentinZoia/go-redis/handler"
	"github.com/ValentinZoia/go-redis/storage"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// representa el cliente de redis
var client *redis.Client

// geoKey
const geoKey = "players"

func main() {
	//Iniciar cliente de redis
	client = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	st := storage.NewStorage(client)

	//iniciar router de gin
	router := gin.Default()

	geoController := handler.NewGeoController(st)

	//Endpoints
	// ginContext es el contexto de la solicitud HTTP, podes acceder
	// a los datos de la solicitud, request y responder con JSON.
	router.GET("/ping", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	//Endpoint apra guardar ubicacion
	router.POST("/location", geoController.CreateLocation)

	//Endpoint para buscar usuarios cercanos
	router.GET("/nearby", geoController.GetNearby)

	//levantar servidor
	router.Run(":8080")
}
