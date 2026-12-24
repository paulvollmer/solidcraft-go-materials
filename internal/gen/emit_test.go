package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFuncName(t *testing.T) {
	cases := map[string]string{
		"aluminum-2024":    "Aluminum2024",
		"stainless-17-4ph": "Stainless174Ph",
		"g10-fr4":          "G10Fr4",
		"pe-hdpe":          "PeHdpe",
		"nylon-pa66":       "NylonPa66",
		"cfrp":             "Cfrp",
	}
	for stem, want := range cases {
		got, err := funcName(stem)
		if err != nil {
			t.Fatalf("funcName(%q): %v", stem, err)
		}
		if got != want {
			t.Fatalf("funcName(%q) = %q, want %q", stem, got, want)
		}
	}
}

func TestDisplayNameStripsTrailingUse(t *testing.T) {
	got := displayName("Aluminum 2024-T3 (aircraft structures)")
	if got != "Aluminum 2024-T3" {
		t.Fatalf("displayName = %q", got)
	}
	kept := displayName("Ductile (nodular) cast iron")
	if kept != "Ductile (nodular) cast iron" {
		t.Fatalf("displayName = %q", kept)
	}
}

func TestEmitAluminum2024(t *testing.T) {
	root, err := moduleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := loadSpec(filepath.Join(root, "specs/metals/aluminum-2024.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	spec.category = "metals"
	spec.base = "aluminum-2024"
	src, err := emit(spec)
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	for _, want := range []string{
		"package metals\n",
		"// Aluminum2024 returns a material.Create for Aluminum 2024-T3 (aircraft structures).",
		"//\tDensity: 2.78 g/cm³",
		"//\tMelting point: 638 °C",
		"//\tTensile strength: 483 MPa",
		"//\tYoung's modulus: 73100 MPa",
		"//\tHardness: 120",
		"//\tElements: Al, Cu, Mg, Mn",
		"// Pass option.WithColor to replace the colour from the spec.",
		"func Aluminum2024(opts ...option.Option) material.Create {",
		"for _, opt := range opts {",
		"opt(&create)",
		`"Aluminum 2024-T3"`,
		"DensityGCm3:  2.78,",
		"material.Color([]int{196, 199, 204})",
		"PhysicalCard: &card,",
		`"family":         "metal"`,
		`"kind":  "density"`,
		`"kg_m3": 2780`,
		`"kind": "tensile_strength"`,
		"4.83e+08",
		`"kind":  "thermal_conductivity"`,
		`"w_m_k": []any{121, 121, 121}`,
		`"kind":  "thermal_expansion"`,
		`"kind":   "specific_heat"`,
		`"j_kg_k": 875`,
		"DielectricIor: 1.5,",
		"Metallic:      1,",
		"Roughness:     0.45,",
		"Pbr:          &pbr,",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("generated source missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Opacity:") {
		t.Fatalf("opaque material should omit Opacity:\n%s", text)
	}
	if strings.Contains(text, "young") || strings.Contains(text, "elasticity") {
		t.Fatalf("elasticity needs a Poisson ratio the spec does not have:\n%s", text)
	}
}

func TestEmitPartialOpacity(t *testing.T) {
	root, err := moduleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := loadSpec(filepath.Join(root, "specs/other/air.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	spec.category = "other"
	spec.base = "air"
	src, err := emit(spec)
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	if !strings.Contains(text, "// Air returns a material.Create for Air (void / ambient fluid reference).") {
		t.Fatalf("air doc comment:\n%s", text)
	}
	if !strings.Contains(text, "//\tElectrical conductivity: 0 S/m") || !strings.Contains(text, "//\tTensile strength: 0 MPa") {
		t.Fatalf("air should keep recorded zeros in the doc comment:\n%s", text)
	}
	if strings.Contains(text, "Melting point:") || strings.Contains(text, "Thermal expansion:") || strings.Contains(text, "Hardness:") {
		t.Fatalf("air doc should omit fields the spec does not record:\n%s", text)
	}
	if !strings.Contains(text, "Opacity:") {
		t.Fatalf("air alpha 40 should set Opacity:\n%s", text)
	}
	if strings.Contains(text, "Pbr:") {
		t.Fatalf("a see-through material cannot carry Pbr:\n%s", text)
	}
	if strings.Contains(text, "tensile_strength") || strings.Contains(text, "thermal_expansion") {
		t.Fatalf("air should omit zero strength and a missing expansion:\n%s", text)
	}
	if !strings.Contains(text, `"family":         "other"`) {
		t.Fatalf("air family:\n%s", text)
	}
}

func TestPhysicalCardsValidate(t *testing.T) {
	if _, err := exec.LookPath("solidcraft-cli"); err != nil {
		t.Skip(err)
	}
	root, err := moduleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	specs, err := loadSpecs(filepath.Join(root, "specs"))
	if err != nil {
		t.Fatal(err)
	}
	commands := make([]map[string]any, 0, len(specs))
	for _, spec := range specs {
		commands = append(commands, map[string]any{
			"command": "material.properties.validate",
			"params":  map[string]any{"card": cardMap(spec)},
		})
	}
	raw, err := json.Marshal(map[string]any{"commands": commands})
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(t.TempDir(), "cards.json")
	if err := os.WriteFile(script, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out.json")
	cmd := exec.Command("solidcraft-cli", "run", script, "--results", "--json-out", out, "--quiet")
	stderr, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("solidcraft-cli: %v\n%s", err, stderr)
	}
}

func TestGenerateWritesCategoryFiles(t *testing.T) {
	root, err := moduleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	n, err := generate(filepath.Join(root, "specs"), out)
	if err != nil {
		t.Fatal(err)
	}
	if n != 119 {
		t.Fatalf("generated %d materials, want 119", n)
	}
	for _, rel := range []string{
		"metals/aluminum-2024.gen.go",
		"polymers/abs.gen.go",
		"ceramics/alumina.gen.go",
		"composites/cfrp.gen.go",
		"other/air.gen.go",
	} {
		if _, err := os.Stat(filepath.Join(out, rel)); err != nil {
			t.Fatal(err)
		}
	}
}
