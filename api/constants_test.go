package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegionToRouteCoversAllRegions(t *testing.T) {
	t.Parallel()
	for _, region := range Regions {
		route, ok := RegionToRoute[region]
		assert.True(t, ok, "missing route mapping for region %q", region)
		assert.NotEmpty(t, route, "empty route mapping for region %q", region)
	}
	assert.Equal(t, RouteAmericas, RegionToRoute[RegionPBE])
}
