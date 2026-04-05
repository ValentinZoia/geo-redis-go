package storage

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Storage struct {
	clientRedis *redis.Client
}

// ctx es un contexto global simple.
var ctx = context.Background()

func (this *Storage) GeoAdd(geoKey, name string, lon, lat float64) error {
	return this.clientRedis.GeoAdd(ctx, geoKey, &redis.GeoLocation{
		Name:      name,
		Latitude:  lat,
		Longitude: lon,
	}).Err()
}

func (this *Storage) GeoSearch(geoKey string, radius, lon, lat float64) ([]string, error) {
	return this.clientRedis.GeoSearch(ctx, geoKey, &redis.GeoSearchQuery{
		Longitude:  lon,
		Latitude:   lat,
		Radius:     radius,
		RadiusUnit: "km",
	}).Result()
}

func NewStorage(cr *redis.Client) *Storage {
	return &Storage{
		clientRedis: cr,
	}
}
