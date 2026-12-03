package chat

import (
	"math"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
)

func validUserLocation(value interface{}) map[string]interface{} {
	location := g.NewVar(value).Map()
	if len(location) == 0 {
		return nil
	}
	if _, ok := location["latitude"]; !ok {
		return nil
	}
	if _, ok := location["longitude"]; !ok {
		return nil
	}
	latitude := g.NewVar(location["latitude"]).Float64()
	longitude := g.NewVar(location["longitude"]).Float64()
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 ||
		math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
		return nil
	}
	coordinateType := strings.ToLower(strings.TrimSpace(g.NewVar(location["coordinate_type"]).String()))
	if coordinateType != "wgs84" {
		return nil
	}
	return map[string]interface{}{
		"latitude":        latitude,
		"longitude":       longitude,
		"coordinate_type": coordinateType,
	}
}
