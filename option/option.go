// Package option overrides fields on a material from this module.
package option

import "github.com/paulvollmer/solidcraft-go/commands/material"

// Option changes a material.Create before the material function returns it.
type Option func(*material.Create)

// WithColor replaces the colour taken from the spec.
// c is a material.Color: "#rrggbb" or [r, g, b], each channel 0–255.
func WithColor(c material.Color) Option {
	return func(create *material.Create) {
		create.Color = &c
	}
}
