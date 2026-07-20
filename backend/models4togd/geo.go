package models4togd

// GeoPoint is a latitude/longitude pair. It is an extension-owned copy of the
// small platform type so this core package stays dependency-light.
type GeoPoint struct {
	Lat, Lng float64
}

// Valid returns whether a GeoPoint is within [-90, 90] latitude and
// [-180, 180] longitude.
func (g GeoPoint) Valid() bool {
	return -90 <= g.Lat && g.Lat <= 90 && -180 <= g.Lng && g.Lng <= 180
}
