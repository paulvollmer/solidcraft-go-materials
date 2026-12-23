package metals_test

import (
	"reflect"
	"testing"

	"github.com/paulvollmer/solidcraft-go-materials/metals"
	"github.com/paulvollmer/solidcraft-go-materials/option"
	"github.com/paulvollmer/solidcraft-go-materials/other"
	"github.com/paulvollmer/solidcraft-go/commands/material"
)

func TestColorOverrideKeepsTheRest(t *testing.T) {
	base := metals.Aluminum6061()
	custom := material.Color([]int{1, 2, 3})
	got := metals.Aluminum6061(option.WithColor(custom))

	if !reflect.DeepEqual(*base.Color, material.Color([]int{196, 199, 204})) {
		t.Fatalf("spec colour = %#v", *base.Color)
	}
	if !reflect.DeepEqual(*got.Color, custom) {
		t.Fatalf("override colour = %#v", *got.Color)
	}
	if got.Name != base.Name || got.DensityGCm3 != base.DensityGCm3 || got.Pbr == nil || *got.Pbr != *base.Pbr {
		t.Fatalf("override changed more than colour: %+v", got)
	}

	air := other.Air(option.WithColor(custom))
	if !reflect.DeepEqual(*air.Color, custom) {
		t.Fatalf("air colour = %#v", *air.Color)
	}
	if air.Opacity == nil || air.Opacity == 0 {
		t.Fatalf("air opacity = %#v", air.Opacity)
	}
}
