package domain_test

import (
	"testing"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

func TestGeofenceContainsOnlyActiveCoordinatesInsideBounds(t *testing.T) {
	zone := domain.Geofence{
		MinLatitude:  4.58,
		MaxLatitude:  4.66,
		MinLongitude: -74.12,
		MaxLongitude: -74.04,
		Active:       true,
	}
	if !zone.Contains(4.62, -74.08) {
		t.Fatal("expected point inside active geofence")
	}
	zone.Active = false
	if zone.Contains(4.62, -74.08) {
		t.Fatal("expected inactive geofence not to contain point")
	}
}
