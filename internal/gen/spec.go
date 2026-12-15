package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// specFile is one material document under specs/<category>/<name>.yaml.
// category is the directory name, which becomes the Go package.
type specFile struct {
	Metadata                    Metadata                    `yaml:"metadata"`
	Description                 string                      `yaml:"description"`
	DescriptiveProperties       DescriptiveProperties       `yaml:"descriptiveProperties"`
	PhysicalProperties          PhysicalProperties          `yaml:"physicalProperties"`
	MechanicalProperties        MechanicalProperties        `yaml:"mechanicalProperties"`
	ElectricalProperties        ElectricalProperties        `yaml:"electricalProperties"`
	ThermalProperties           ThermalProperties           `yaml:"thermalProperties"`
	ComponentElementsProperties ComponentElementsProperties `yaml:"componentElementsProperties"`
	PbrMaterial                 PbrMaterial                 `yaml:"pbrMaterial"`

	category string
	base     string // file name without extension
}

// PbrMaterial is the opaque physically based look. SolidCraft accepts it
// only on a fully opaque material: dielectric IOR 1–3, metallic 0–1,
// roughness 0.045–1.
type PbrMaterial struct {
	DielectricIor float64 `yaml:"dielectricIor"`
	Metallic      float64 `yaml:"metallic"`
	Roughness     float64 `yaml:"roughness"`
}

type Metadata struct {
	Name string `yaml:"name"`
}

type DescriptiveProperties struct {
	Color Color `yaml:"color"`
}

type Color struct {
	Red   int `yaml:"red"`
	Green int `yaml:"green"`
	Blue  int `yaml:"blue"`
	Alpha int `yaml:"alpha"`
}

type PhysicalProperties struct {
	Density                float64  `yaml:"density"`                // g/cm³
	MeltingPoint           *float64 `yaml:"meltingPoint"`           // °C
	ThermalConductivity    *float64 `yaml:"thermalConductivity"`    // W/(m·K)
	ElectricalConductivity *float64 `yaml:"electricalConductivity"` // S/m
}

type MechanicalProperties struct {
	TensileStrength   *float64 `yaml:"tensileStrength"`   // MPa
	YieldStrength     *float64 `yaml:"yieldStrength"`     // MPa
	YoungsModulus     *float64 `yaml:"youngsModulus"`     // MPa; not copied onto the card, see card.go
	ElongationAtBreak *float64 `yaml:"elongationAtBreak"` // %
	Hardness          *float64 `yaml:"harness"`           // YAML key is harness
}

type ElectricalProperties struct {
	DielectricStrength    *float64 `yaml:"dielectricStrength"`    // V/m
	ElectricalResistivity *float64 `yaml:"electricalResistivity"` // Ω·m
}

type ThermalProperties struct {
	SpecificHeatCapacity        *float64 `yaml:"specificHeatCapacity"`        // J/(kg·K)
	ThermalExpansionCoefficient *float64 `yaml:"thermalExpansionCoefficient"` // 1/°C
}

type ComponentElementsProperties struct {
	FlammabilityRating string   `yaml:"flammabilityRating"`
	ToxicityLevel      string   `yaml:"toxicityLevel"`
	Elements           []string `yaml:"elements"`
}

func loadSpecs(dir string) ([]specFile, error) {
	var out []specFile
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}

		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) != 2 {
			return fmt.Errorf("%s: expected specs/<category>/<material>.yaml", rel)
		}

		spec, err := loadSpec(path)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}

		spec.category = parts[0]
		spec.base = strings.TrimSuffix(parts[1], ext)
		out = append(out, spec)

		return nil
	})

	if err != nil {
		return nil, err
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("no yaml files in %s", dir)
	}

	return out, nil
}

func loadSpec(path string) (specFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return specFile{}, err
	}

	var spec specFile
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		return specFile{}, err
	}

	return spec, nil
}
