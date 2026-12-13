package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	sourceID    = "spec"
	sourceTitle = "Approximate values shipped with solidcraft-go-materials"
	mpaToPa     = 1e6
	gCm3ToKgM3  = 1000
)

// cardProperty is one schema-1 property the spec can fill without inventing
// a value. Young's modulus is left out: isotropic elasticity also requires a
// Poisson ratio, and the specs do not record one.
type cardProperty struct {
	kind   string
	field  string
	value  float64
	vector bool // three equal components plus material-local axes
}

func cardFamily(spec specFile) string {
	switch spec.category {
	case "metals":
		return "metal"
	case "polymers":
		return "polymer"
	case "ceramics":
		switch spec.base {
		case "glass-borosilicate", "glass-soda-lime", "quartz":
			return "glass"
		default:
			return "other"
		}
	case "other":
		if strings.HasPrefix(spec.base, "wood-") {
			return "wood"
		}
		return "other"
	default:
		return "other"
	}
}

// cardMap is the schema-1 physical card for spec. material.Create.PhysicalCard
// points at a map of this shape.
func cardMap(spec specFile) map[string]any {
	props := make([]any, 0, 6)
	for _, prop := range cardProperties(spec) {
		data := map[string]any{"kind": prop.kind}
		if prop.vector {
			data[prop.field] = []any{prop.value, prop.value, prop.value}
			data["axes"] = "material123"
		} else {
			data[prop.field] = prop.value
		}
		props = append(props, map[string]any{
			"data":      data,
			"source_id": sourceID,
		})
	}
	return map[string]any{
		"schema_version": 1,
		"designation":    displayName(spec.Description),
		"family":         cardFamily(spec),
		"sources": []any{
			map[string]any{
				"id":    sourceID,
				"title": sourceTitle,
				"kind":  "illustrative",
			},
		},
		"properties": props,
	}
}

func cardProperties(spec specFile) []cardProperty {
	var out []cardProperty
	if spec.PhysicalProperties.Density > 0 {
		out = append(out, cardProperty{
			kind:  "density",
			field: "kg_m3",
			value: spec.PhysicalProperties.Density * gCm3ToKgM3,
		})
	}
	if v := positive(spec.MechanicalProperties.TensileStrength); v != nil {
		out = append(out, cardProperty{kind: "tensile_strength", field: "pa", value: *v * mpaToPa})
	}
	if v := positive(spec.MechanicalProperties.YieldStrength); v != nil {
		out = append(out, cardProperty{kind: "yield_strength", field: "pa", value: *v * mpaToPa})
	}
	if v := positive(spec.PhysicalProperties.ThermalConductivity); v != nil {
		out = append(out, cardProperty{kind: "thermal_conductivity", field: "w_m_k", value: *v, vector: true})
	}
	// Expansion may be zero or negative. An omitted field stays unknown.
	if v := spec.ThermalProperties.ThermalExpansionCoefficient; v != nil {
		out = append(out, cardProperty{kind: "thermal_expansion", field: "per_k", value: *v, vector: true})
	}
	if v := positive(spec.ThermalProperties.SpecificHeatCapacity); v != nil {
		out = append(out, cardProperty{kind: "specific_heat", field: "j_kg_k", value: *v})
	}
	return out
}

func positive(v *float64) *float64 {
	if v == nil || *v <= 0 {
		return nil
	}
	return v
}

func writeCard(w io.Writer, spec specFile) {
	fmt.Fprintf(w, "\tcard := map[string]any{\n")
	fmt.Fprintf(w, "\t\t\"schema_version\": 1,\n")
	fmt.Fprintf(w, "\t\t\"designation\": %s,\n", strconv.Quote(displayName(spec.Description)))
	fmt.Fprintf(w, "\t\t\"family\": %s,\n", strconv.Quote(cardFamily(spec)))
	fmt.Fprintf(w, "\t\t\"sources\": []any{\n")
	fmt.Fprintf(w, "\t\t\tmap[string]any{\n")
	fmt.Fprintf(w, "\t\t\t\t\"id\": %s,\n", strconv.Quote(sourceID))
	fmt.Fprintf(w, "\t\t\t\t\"title\": %s,\n", strconv.Quote(sourceTitle))
	fmt.Fprintf(w, "\t\t\t\t\"kind\": \"illustrative\",\n")
	fmt.Fprintf(w, "\t\t\t},\n")
	fmt.Fprintf(w, "\t\t},\n")
	fmt.Fprintf(w, "\t\t\"properties\": []any{\n")
	for _, prop := range cardProperties(spec) {
		writeCardProperty(w, prop)
	}
	fmt.Fprintf(w, "\t\t},\n")
	fmt.Fprintf(w, "\t}\n")
}

func writeCardProperty(w io.Writer, prop cardProperty) {
	fmt.Fprintf(w, "\t\t\tmap[string]any{\n")
	fmt.Fprintf(w, "\t\t\t\t\"data\": map[string]any{\n")
	fmt.Fprintf(w, "\t\t\t\t\t\"kind\": %s,\n", strconv.Quote(prop.kind))
	if prop.vector {
		n := goFloat(prop.value)
		fmt.Fprintf(w, "\t\t\t\t\t%q: []any{%s, %s, %s},\n", prop.field, n, n, n)
		fmt.Fprintf(w, "\t\t\t\t\t\"axes\": \"material123\",\n")
	} else {
		fmt.Fprintf(w, "\t\t\t\t\t%q: %s,\n", prop.field, goFloat(prop.value))
	}
	fmt.Fprintf(w, "\t\t\t\t},\n")
	fmt.Fprintf(w, "\t\t\t\t\"source_id\": %s,\n", strconv.Quote(sourceID))
	fmt.Fprintf(w, "\t\t\t},\n")
}

func goFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}
