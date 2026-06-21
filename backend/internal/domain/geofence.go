package domain

type Geofence struct {
	ID           string
	Name         string
	MinLatitude  float64
	MaxLatitude  float64
	MinLongitude float64
	MaxLongitude float64
	Critical     bool
	Active       bool
}

func (geofence Geofence) Contains(latitude, longitude float64) bool {
	return geofence.Active &&
		latitude >= geofence.MinLatitude &&
		latitude <= geofence.MaxLatitude &&
		longitude >= geofence.MinLongitude &&
		longitude <= geofence.MaxLongitude
}
