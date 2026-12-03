package chat

import "math"

const (
	gcjSemiMajorAxis = 6378245.0
	gcjEccentricity  = 0.00669342162296594323
)

// inMainlandChina reports whether a WGS84 point falls in the box used by the
// public GCJ-02 offset. Points outside are left unchanged and are not sent to
// QWeather.
func inMainlandChina(latitude, longitude float64) bool {
	return longitude >= 72.004 && longitude <= 137.8347 && latitude >= 0.8293 && latitude <= 55.8271
}

// wgs84ToGCJ02 converts a mainland coordinate. Inputs and outputs are latitude, longitude.
func wgs84ToGCJ02(latitude, longitude float64) (float64, float64) {
	x, y := longitude-105.0, latitude-35.0
	dLat := offsetLatitude(x, y)
	dLng := offsetLongitude(x, y)

	radLat := latitude * math.Pi / 180.0
	sinLat := math.Sin(radLat)
	magic := 1.0 - gcjEccentricity*sinLat*sinLat
	sqrtMagic := math.Sqrt(magic)

	dLat = dLat * 180.0 / ((gcjSemiMajorAxis * (1.0 - gcjEccentricity)) / (magic * sqrtMagic) * math.Pi)
	dLng = dLng * 180.0 / (gcjSemiMajorAxis / sqrtMagic * math.Cos(radLat) * math.Pi)
	return latitude + dLat, longitude + dLng
}

func offsetLatitude(x, y float64) float64 {
	result := -100.0 + 2.0*x + 3.0*y + 0.2*y*y + 0.1*x*y + 0.2*math.Sqrt(math.Abs(x))
	result += (20.0*math.Sin(6.0*x*math.Pi) + 20.0*math.Sin(2.0*x*math.Pi)) * 2.0 / 3.0
	result += (20.0*math.Sin(y*math.Pi) + 40.0*math.Sin(y/3.0*math.Pi)) * 2.0 / 3.0
	result += (160.0*math.Sin(y/12.0*math.Pi) + 320.0*math.Sin(y*math.Pi/30.0)) * 2.0 / 3.0
	return result
}

func offsetLongitude(x, y float64) float64 {
	result := 300.0 + x + 2.0*y + 0.1*x*x + 0.1*x*y + 0.1*math.Sqrt(math.Abs(x))
	result += (20.0*math.Sin(6.0*x*math.Pi) + 20.0*math.Sin(2.0*x*math.Pi)) * 2.0 / 3.0
	result += (20.0*math.Sin(x*math.Pi) + 40.0*math.Sin(x/3.0*math.Pi)) * 2.0 / 3.0
	result += (150.0*math.Sin(x/12.0*math.Pi) + 300.0*math.Sin(x/30.0*math.Pi)) * 2.0 / 3.0
	return result
}
