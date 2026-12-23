package main

import (
	"bytes"
	"fmt"
	"go/format"
	"go/token"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// material.Create requires a name of 1 to 128 characters and a density
// above 0 and at most 1000 g/cm³.
const (
	maxNameLen = 128
	maxDensity = 1000
)

var trailingUse = regexp.MustCompile(`\s+\([^)]*\)\s*$`)

// displayName is the material.Create name. A trailing parenthetical is a
// use note in the spec ("Aluminum 2024-T3 (aircraft structures)") and is
// not part of the material name.
func displayName(description string) string {
	return strings.TrimSpace(trailingUse.ReplaceAllString(description, ""))
}

// funcName turns a spec file stem (aluminum-2024) into an exported Go name.
func funcName(stem string) (string, error) {
	parts := strings.FieldsFunc(stem, func(r rune) bool {
		return r == '-' || r == '_' || r == ' '
	})
	var b strings.Builder
	for _, part := range parts {
		b.WriteString(exportPart(part))
	}
	name := b.String()
	if !token.IsIdentifier(name) || !startsUpper(name) {
		return "", fmt.Errorf("stem %q is not an exported Go name (%q)", stem, name)
	}
	return name, nil
}

func exportPart(part string) string {
	rs := []rune(part)
	for i, r := range rs {
		if unicode.IsLetter(r) {
			rs[i] = unicode.ToUpper(r)
			return string(rs)
		}
	}
	return part
}

// writeFuncDoc documents one generated material function with the spec
// description and every recorded property, in spec units. A missing field
// is left out. A recorded zero is kept.
func writeFuncDoc(w io.Writer, fn string, spec specFile) {
	fmt.Fprintf(w, "// %s returns a material.Create for %s.\n", fn, oneLine(spec.Description))
	fmt.Fprintf(w, "//\n")
	fmt.Fprintf(w, "// Pass option.WithColor to replace the colour from the spec.\n")
	fmt.Fprintf(w, "//\n// Properties:\n//\n")
	for _, line := range propertyLines(spec) {
		fmt.Fprintf(w, "//\t%s\n", line)
	}
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func propertyLines(spec specFile) []string {
	var lines []string
	p := spec.PhysicalProperties
	lines = append(lines, fmt.Sprintf("Density: %s g/cm³", goFloat(p.Density)))
	addFloat(&lines, "Melting point", "°C", p.MeltingPoint)
	addFloat(&lines, "Thermal conductivity", "W/(m·K)", p.ThermalConductivity)
	addFloat(&lines, "Electrical conductivity", "S/m", p.ElectricalConductivity)

	m := spec.MechanicalProperties
	addFloat(&lines, "Tensile strength", "MPa", m.TensileStrength)
	addFloat(&lines, "Yield strength", "MPa", m.YieldStrength)
	addFloat(&lines, "Young's modulus", "MPa", m.YoungsModulus)
	addFloat(&lines, "Elongation at break", "%", m.ElongationAtBreak)
	addFloat(&lines, "Hardness", "", m.Hardness)

	e := spec.ElectricalProperties
	addFloat(&lines, "Dielectric strength", "V/m", e.DielectricStrength)
	addFloat(&lines, "Electrical resistivity", "Ω·m", e.ElectricalResistivity)

	th := spec.ThermalProperties
	addFloat(&lines, "Specific heat capacity", "J/(kg·K)", th.SpecificHeatCapacity)
	addFloat(&lines, "Thermal expansion", "1/°C", th.ThermalExpansionCoefficient)

	c := spec.ComponentElementsProperties
	addText(&lines, "Flammability", c.FlammabilityRating)
	addText(&lines, "Toxicity", c.ToxicityLevel)
	if len(c.Elements) > 0 {
		parts := make([]string, 0, len(c.Elements))
		for _, el := range c.Elements {
			if el = oneLine(el); el != "" {
				parts = append(parts, el)
			}
		}
		if len(parts) > 0 {
			lines = append(lines, "Elements: "+strings.Join(parts, ", "))
		}
	}
	return lines
}

func addFloat(lines *[]string, label, unit string, v *float64) {
	if v == nil {
		return
	}
	text := label + ": " + goFloat(*v)
	if unit != "" {
		text += " " + unit
	}
	*lines = append(*lines, text)
}

func addText(lines *[]string, label, v string) {
	v = oneLine(v)
	if v == "" {
		return
	}
	*lines = append(*lines, label+": "+v)
}

func startsUpper(name string) bool {
	for _, r := range name {
		return unicode.IsUpper(r)
	}
	return false
}

func validate(spec specFile) error {
	if spec.category == "" || !token.IsIdentifier(spec.category) || token.IsKeyword(spec.category) {
		return fmt.Errorf("category %q is not a Go package name", spec.category)
	}
	if _, err := funcName(spec.base); err != nil {
		return err
	}
	name := displayName(spec.Description)
	if name == "" || len(name) > maxNameLen {
		return fmt.Errorf("name %q must be 1 to %d characters", name, maxNameLen)
	}
	density := spec.PhysicalProperties.Density
	if density <= 0 || density > maxDensity {
		return fmt.Errorf("density %v g/cm³ must be above 0 and at most %d", density, maxDensity)
	}
	c := spec.DescriptiveProperties.Color
	for _, channel := range []struct {
		label string
		value int
	}{
		{"red", c.Red},
		{"green", c.Green},
		{"blue", c.Blue},
		{"alpha", c.Alpha},
	} {
		if channel.value < 0 || channel.value > 255 {
			return fmt.Errorf("color %s %d is outside 0–255", channel.label, channel.value)
		}
	}
	return validatePbr(spec.PbrMaterial)
}

func validatePbr(p PbrMaterial) error {
	if p.DielectricIor < 1 || p.DielectricIor > 3 {
		return fmt.Errorf("dielectricIor %v is outside 1–3", p.DielectricIor)
	}
	if p.Metallic < 0 || p.Metallic > 1 {
		return fmt.Errorf("metallic %v is outside 0–1", p.Metallic)
	}
	if p.Roughness < 0.045 || p.Roughness > 1 {
		return fmt.Errorf("roughness %v is outside 0.045–1", p.Roughness)
	}
	return nil
}

func emit(spec specFile) ([]byte, error) {
	if err := validate(spec); err != nil {
		return nil, err
	}
	fn, err := funcName(spec.base)
	if err != nil {
		return nil, err
	}
	c := spec.DescriptiveProperties.Color
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by internal/gen. DO NOT EDIT.\n\n")
	fmt.Fprintf(&b, "package %s\n\n", spec.category)
	fmt.Fprintf(&b, "import (\n\t%q\n\t%q\n)\n\n",
		"github.com/paulvollmer/solidcraft-go-materials/option",
		"github.com/paulvollmer/solidcraft-go/commands/material")
	writeFuncDoc(&b, fn, spec)
	fmt.Fprintf(&b, "func %s(opts ...option.Option) material.Create {\n", fn)
	fmt.Fprintf(&b, "\tcolor := material.Color([]int{%d, %d, %d})\n", c.Red, c.Green, c.Blue)
	writeCard(&b, spec)
	// material.create accepts pbr only on an opaque look.
	opaque := c.Alpha == 255
	if opaque {
		p := spec.PbrMaterial
		fmt.Fprintf(&b, "\tpbr := material.PbrParameters{\n")
		fmt.Fprintf(&b, "\t\tDielectricIor: %s,\n", goFloat(p.DielectricIor))
		fmt.Fprintf(&b, "\t\tMetallic:      %s,\n", goFloat(p.Metallic))
		fmt.Fprintf(&b, "\t\tRoughness:     %s,\n", goFloat(p.Roughness))
		fmt.Fprintf(&b, "\t}\n")
	}
	fmt.Fprintf(&b, "\tcreate := material.Create{\n")
	fmt.Fprintf(&b, "\t\tName:        %s,\n", strconv.Quote(displayName(spec.Description)))
	fmt.Fprintf(&b, "\t\tDensityGCm3: %s,\n", strconv.FormatFloat(spec.PhysicalProperties.Density, 'g', -1, 64))
	fmt.Fprintf(&b, "\t\tColor:       &color,\n")
	if !opaque {
		opacity := float64(c.Alpha) / 255
		fmt.Fprintf(&b, "\t\tOpacity:     %s,\n", strconv.FormatFloat(opacity, 'g', -1, 64))
	} else {
		fmt.Fprintf(&b, "\t\tPbr:         &pbr,\n")
	}
	fmt.Fprintf(&b, "\t\tPhysicalCard: &card,\n")
	fmt.Fprintf(&b, "\t}\n")
	fmt.Fprintf(&b, "\tfor _, opt := range opts {\n")
	fmt.Fprintf(&b, "\t\topt(&create)\n")
	fmt.Fprintf(&b, "\t}\n")
	fmt.Fprintf(&b, "\treturn create\n}\n")
	return format.Source(b.Bytes())
}
