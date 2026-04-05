package handler

import (
	"net/http"
	"strconv"

	"github.com/ValentinZoia/go-redis/storage"
	"github.com/gin-gonic/gin"
)

// geoKey
const geoKey = "players"

type GeoController struct {
	st *storage.Storage
}

func NewGeoController(st *storage.Storage) *GeoController {
	return &GeoController{
		st: st,
	}
}

// DTO, representa el body de la request para guardar ubicacion
type LocationRequest struct {
	UserID string  `json:"user_id"` // lo voy a usar como username
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
}

func (this *GeoController) CreateLocation(c *gin.Context) {
	var req LocationRequest

	//hay que convertir el body de la request a LocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	//Guardamos la ubicacion en redis usando GEOADD
	if err := this.st.GeoAdd(geoKey, req.UserID, req.Lon, req.Lat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "location saved",
	})
}

func (this *GeoController) GetNearby(c *gin.Context) {
	//los query params vienen como string
	// Ej: /nearby?lat=-34.60&lng=-58.38&radius=5
	//
	lat := c.Query("lat")
	lon := c.Query("lon")
	radius := c.Query("radius")

	// Convertimos los query params a float64
	latFloat, err := strconv.ParseFloat(lat, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid lat",
		})
		return
	}
	lonFloat, err := strconv.ParseFloat(lon, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid lng",
		})
		return
	}
	radiusFloat, err := strconv.ParseFloat(radius, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid radius",
		})
		return
	}

	// Buscamos usuarios cercanos usando GEORADIUS
	users, err := this.st.GeoSearch(geoKey, radiusFloat, lonFloat, latFloat)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})
}
