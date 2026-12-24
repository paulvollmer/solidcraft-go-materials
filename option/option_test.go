package option_test

import (
	"reflect"
	"testing"

	"github.com/paulvollmer/solidcraft-go-materials/option"
	"github.com/paulvollmer/solidcraft-go/commands/material"
)

func TestWithColor(t *testing.T) {
	c := material.Color([]int{9, 8, 7})
	create := material.Create{Name: "x", DensityGCm3: 1}
	option.WithColor(c)(&create)
	if create.Color == nil {
		t.Fatal("Color is nil")
	}
	if !reflect.DeepEqual(*create.Color, c) {
		t.Fatalf("Color = %#v", *create.Color)
	}
	if create.Name != "x" || create.DensityGCm3 != 1 {
		t.Fatalf("WithColor changed %+v", create)
	}
}
