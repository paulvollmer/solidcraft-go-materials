# solidcraft-go-materials

[![Go Reference](https://pkg.go.dev/badge/github.com/paulvollmer/solidcraft-go-materials.svg)](https://pkg.go.dev/github.com/paulvollmer/solidcraft-go-materials)
[![CI](https://github.com/paulvollmer/solidcraft-go-materials/actions/workflows/ci.yaml/badge.svg)](https://github.com/paulvollmer/solidcraft-go-materials/actions/workflows/ci.yaml)

Engineering materials for [`solidcraft-go`](https://github.com/paulvollmer/solidcraft-go). Each material is one function that returns [`material.Create`](https://pkg.go.dev/github.com/paulvollmer/solidcraft-go/commands/material), ready for `MaterialCreate` and `MaterialAssign`.

Numbers are approximate stock values. Every physical card marks its source `illustrative`.


![](./examples/showcase/showcase-screenshot.png)

## Use

```go
import (
	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go-materials/metals"
	"github.com/paulvollmer/solidcraft-go-materials/option"
	"github.com/paulvollmer/solidcraft-go/commands/material"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"
)

func part() *design.Design {
	m := metals.Aluminum6061()
	body := "Box"
	return design.NewDesign().
		MaterialCreate(m).
		SolidBox(solid.Box{
			Name:     body,
			BodyName: body,
			Length:   sc.MM(40),
			Width:    sc.MM(40),
			Height:   sc.MM(20),
		}).
		MaterialAssign(material.Assign{
			Bodies:   sc.Names(body),
			Material: m.Name,
		})
}
```

A call with no options uses the colour from the spec. `option.WithColor` replaces that colour. The value is a `material.Color`: `"#rrggbb"` or `[r, g, b]`, each channel 0–255.

```go
m := metals.Aluminum6061(option.WithColor(material.Color([]int{180, 30, 30})))
```

Import the category package you need:

| Package | Path |
|---------|------|
| Metals | `github.com/paulvollmer/solidcraft-go-materials/metals` |
| Polymers | `github.com/paulvollmer/solidcraft-go-materials/polymers` |
| Ceramics | `github.com/paulvollmer/solidcraft-go-materials/ceramics` |
| Composites | `github.com/paulvollmer/solidcraft-go-materials/composites` |
| Other | `github.com/paulvollmer/solidcraft-go-materials/other` |

The function name is the YAML file stem with each `-` segment exported: `aluminum-6061` is `Aluminum6061`, `stainless-17-4ph` is `Stainless174Ph`, `g10-fr4` is `G10Fr4`, `pe-hdpe` is `PeHdpe`.

`examples/showcase` places one 20 mm box for every material, ten columns wide, with metals, polymers, ceramics, composites, and other on separate rows. A note on the top face of each box names its material. From that directory, `go run .` writes `showcase.sc`.

## What a function returns

Each generated function is `func Name(opts ...option.Option) material.Create`. Options run after the spec values are filled, so a later option wins. With no options, the result matches the spec.

Each function has a doc comment. The first line is the spec `description`, use note included. The comment then lists every property the spec records, in spec units. A missing field is omitted. A recorded zero is kept. Young's modulus is listed there and is still left off the physical card.

`material.Create` is filled as follows.

| Field | Source |
|-------|--------|
| `Name` | `description`, after a trailing parenthetical use note is removed. `Aluminum 2024-T3 (aircraft structures)` becomes `Aluminum 2024-T3`. A parenthetical that is not at the end stays: `Ductile (nodular) cast iron`. Length is 1 to 128 characters. |
| `DensityGCm3` | `physicalProperties.density`, in g/cm³. It must be above 0 and at most 1000. |
| `Color` | `descriptiveProperties.color` red, green, and blue, each 0–255. `option.WithColor` replaces it. |
| `Opacity` | `alpha / 255` when alpha is below 255. Alpha 255 leaves `Opacity` unset (fully opaque). |
| `Pbr` | `pbrMaterial`: `dielectricIor` 1–3, `metallic` 0–1, `roughness` 0.045–1. Written when alpha is 255. SolidCraft accepts a PBR look only on an opaque material, so a see-through spec keeps the numbers in YAML and leaves `Pbr` unset. |
| `PhysicalCard` | Schema 1 card described below. The card density does not replace `DensityGCm3`. SolidCraft keeps the assigned density and the card separate. |

`material.create` refuses a name that matches a built-in material, ignoring letter case. The shipped name `Polycarbonate` matches the built-in `polycarbonate`. Rename that value before `MaterialCreate`. The showcase appends ` (library)`.

## Physical card

`internal/gen` copies a property only when the spec records a usable number. Thermal conductivity and thermal expansion are written as three equal components with `axes: material123`.

| Spec field | Card `kind` | Card field | Rule |
|------------|-------------|------------|------|
| `density` (g/cm³) | `density` | `kg_m3` | multiplied by 1000 |
| `tensileStrength` (MPa) | `tensile_strength` | `pa` | multiplied by 1e6; omitted when missing or not above 0 |
| `yieldStrength` (MPa) | `yield_strength` | `pa` | multiplied by 1e6; omitted when missing or not above 0 |
| `thermalConductivity` (W/(m·K)) | `thermal_conductivity` | `w_m_k` | omitted when missing or not above 0 |
| `thermalExpansionCoefficient` (1/°C) | `thermal_expansion` | `per_k` | zero and negative values are kept; a missing field stays unknown |
| `specificHeatCapacity` (J/(kg·K)) | `specific_heat` | `j_kg_k` | omitted when missing or not above 0 |

`family` comes from the category:

| Category | `family` |
|----------|----------|
| `metals` | `metal` |
| `polymers` | `polymer` |
| `ceramics`, stem `glass-borosilicate`, `glass-soda-lime`, or `quartz` | `glass` |
| `ceramics`, any other stem | `other` |
| `other`, stem starting with `wood-` | `wood` |
| `composites`, and the rest of `other` | `other` |

`youngsModulus` is parsed and then left off the card. Isotropic elasticity also needs a Poisson ratio, and the specs do not record one.

## Spec fields kept in YAML

These fields are in the YAML files, with the units below. The generator lists them in the function comment. It does not load them into `material.Create` or the physical card.

| Block | Fields | Units |
|-------|--------|-------|
| physicalProperties | meltingPoint | °C |
| | electricalConductivity | S/m |
| mechanicalProperties | elongationAtBreak | % |
| | harness | hardness number (HB/HV class; the YAML key is `harness`) |
| electricalProperties | dielectricStrength | V/m |
| | electricalResistivity | Ω·m |
| componentElementsProperties | flammabilityRating, toxicityLevel, elements | text |

## Layout

```
specs/<category>/<stem>.yaml    source
<category>/<stem>.gen.go        generated; do not edit
internal/gen/                   generator
examples/showcase/              one box per material
```

A spec lives at `specs/<category>/<stem>.yaml`. `metadata.name` matches the stem. `description` is the material name shown in SolidCraft.

## Regenerate

```
make gen
```

That builds `internal/gen` and writes one `*.gen.go` file per spec. The same command is `go run ./internal/gen`.

| Flag | Default | Meaning |
|------|---------|---------|
| `-specs` | `<module>/specs` | category folders of material YAML |
| `-out` | module root | receives `<category>/<stem>.gen.go` |

`make clear` deletes the `internal/gen/gen` binary and every `*.gen.go` file under the five category directories.

Requires Go 1.27. Generator tests: `go test ./internal/gen`. `TestPhysicalCardsValidate` also needs `solidcraft-cli` on `PATH` and skips when it is absent.

## Add a material

1. Add `specs/<category>/<stem>.yaml`. The category is a Go package name and not a keyword. The current categories are `metals`, `polymers`, `ceramics`, `composites`, and `other`.
2. Set `metadata.name` to the file stem. The stem must become one exported Go identifier, and that identifier must be unique inside the category.
3. Set `description`, an RGB color with each channel from 0 to 255, and a density above 0 and at most 1000 g/cm³. Put a use note in a parenthetical at the end of `description` when it should not be part of `Name`.
4. Run `make gen` and commit the spec together with the generated file.

## Inventory

## Inventory

### metals/ (57)

| Name | Description |
|------|-------------|
| `aluminum-6061` | Aluminum 6061-T6 (general structural) |
| `aluminum-7075` | Aluminum 7075-T6 (high strength aerospace) |
| `aluminum-5052` | Aluminum 5052-H32 (sheet, good formability) |
| `aluminum-2024` | Aluminum 2024-T3 (aircraft structures) |
| `aluminum-cast-a356` | Cast aluminum A356-T6 |
| `aluminum-5083` | Aluminum 5083-H111 (rolled sheet 3.0 to 6.3 mm) |
| `aluminum-6063` | Aluminum 6063-T6 (extruded profile, wall at most 10 mm) |
| `aluminum-6082` | Aluminum 6082-T6 (extruded, section 5 to 20 mm) |
| `steel-mild-a36` | Mild structural steel ASTM A36 |
| `steel-1018` | Cold-drawn low-carbon steel 1018 |
| `steel-1045` | Medium-carbon steel 1045 |
| `steel-4130` | Chromoly steel 4130 (normalized/HT) |
| `steel-4140` | Alloy steel 4140 (heat treatable) |
| `steel-a2-tool` | A2 tool steel (air-hardening) |
| `steel-d2-tool` | D2 tool steel (high wear resistance) |
| `steel-spring` | Spring steel (e.g. 1075/1095 class) |
| `steel-s235` | Structural steel S235 (EN 10025-2, thickness at most 40 mm) |
| `steel-s275` | Structural steel S275JR (EN 10025-2, thickness at most 16 mm) |
| `steel-s355` | Structural steel S355 (EN 10025-2, thickness at most 40 mm) |
| `steel-s460-n` | Structural steel S460N (EN 10025-3, thickness 3 to 16 mm) |
| `steel-c45-qt` | Engineering steel C45+QT (EN 10083-2, diameter at most 16 mm) |
| `steel-42crmo4-qt` | Engineering steel 42CrMo4+QT (EN 10083-3, diameter at most 16 mm) |
| `steel-sa106-b` | Carbon steel pipe SA-106 Grade B (seamless, high-temperature service) |
| `steel-sa516-gr70` | Pressure-vessel steel SA-516 Grade 70 |
| `steel-api-5l-x52` | Line pipe steel API 5L X52 (PSL 2) |
| `steel-api-5l-x65` | Line pipe steel API 5L X65 (PSL 2) |
| `steel-sa387-gr11-cl2` | Cr-Mo steel SA-387 Grade 11 Class 2 (1.25Cr-0.5Mo) |
| `steel-sa387-gr22-cl2` | Cr-Mo steel SA-387 Grade 22 Class 2 (2.25Cr-1Mo) |
| `stainless-303` | Stainless steel 303 (free-machining) |
| `stainless-304` | Stainless steel 304 / 304L (austenitic) |
| `stainless-316` | Stainless steel 316 / 316L (marine) |
| `stainless-410` | Stainless steel 410 (martensitic) |
| `stainless-17-4ph` | Stainless steel 17-4PH (precipitation hardening) |
| `cast-iron-gray` | Gray cast iron (general machine bases) |
| `cast-iron-ductile` | Ductile (nodular) cast iron |
| `cast-iron-gjl-250` | Gray cast iron EN-GJL-250 (lamellar graphite) |
| `cast-iron-gjs-400-15` | Ductile cast iron EN-GJS-400-15 (spheroidal graphite) |
| `brass-c360` | Free-cutting brass C360 |
| `brass-cu-zn37` | Brass CuZn37 R350 (rolled strip) |
| `bronze-bearing` | Bearing bronze (e.g. C932 / SAE 660) |
| `bronze-phosphor` | Phosphor bronze (springs, contacts) |
| `copper-c110` | Electrolytic tough pitch copper C110 |
| `copper-beryllium` | Beryllium copper (high strength springs) |
| `titanium-grade2` | Commercially pure titanium Grade 2 |
| `titanium-grade5` | Titanium Ti-6Al-4V Grade 5 |
| `magnesium-az31` | Magnesium alloy AZ31B (sheet) |
| `zinc` | Zinc (die cast / galvanizing base) |
| `nickel-200` | Commercially pure nickel 200 |
| `invar-36` | Invar 36 (low thermal expansion) |
| `hastelloy-c276` | Hastelloy C-276 (corrosion resistant) |
| `inconel-718` | Inconel 718 (high-temp nickel alloy) |
| `tungsten` | Tungsten (high density, high melt) |
| `molybdenum` | Molybdenum (high-temp structural) |
| `lead` | Lead (ballast, radiation shielding) |
| `tin` | Tin (solder, coatings) |
| `silver` | Silver (electrical contacts, thermal) |
| `gold` | Gold (contacts, plating reference) |

### polymers/ (30)

| Name | Description |
|------|-------------|
| `pla` | PLA thermoplastic for FDM |
| `petg` | PETG filament / sheet |
| `abs` | ABS thermoplastic |
| `asa` | ASA (UV-stable ABS alternative) |
| `nylon-pa6` | Polyamide PA6 (nylon 6) |
| `nylon-pa66` | Polyamide PA66 (nylon 6/6) |
| `nylon-pa12` | Polyamide PA12 (nylon 12) |
| `polycarbonate` | Polycarbonate (PC) |
| `acrylic-pmma` | Acrylic PMMA (plexiglass) |
| `pom-delrin` | Acetal POM (Delrin) |
| `pe-hdpe` | High-density polyethylene (HDPE) |
| `pe-ldpe` | Low-density polyethylene (LDPE) |
| `pe-uhmw` | UHMW polyethylene |
| `pp` | Polypropylene (PP) |
| `pvc` | Polyvinyl chloride (PVC) |
| `ptfe` | PTFE (Teflon) |
| `peek` | PEEK (high-performance polymer) |
| `pei-ultem` | PEI Ultem |
| `pps` | Polyphenylene sulfide (PPS) |
| `pbt` | Polybutylene terephthalate (PBT) |
| `tpu` | Thermoplastic polyurethane (TPU) |
| `tpe` | Thermoplastic elastomer (TPE) |
| `silicone` | Silicone rubber (VMQ) |
| `epoxy` | Epoxy resin (cast/adhesive matrix) |
| `polyurethane` | Polyurethane (cast / foam base) |
| `rubber-natural` | Natural rubber (NR) |
| `rubber-nbr` | Nitrile rubber NBR |
| `rubber-epdm` | EPDM rubber |
| `rubber-fkm` | Fluoroelastomer FKM (Viton class) |
| `phenolic` | Phenolic resin (Bakelite class) |

### ceramics/ (10)

| Name | Description |
|------|-------------|
| `alumina` | Alumina ceramic (Al2O3) |
| `zirconia` | Zirconia ceramic (ZrO2) |
| `silicon-carbide` | Silicon carbide (SiC) |
| `silicon-nitride` | Silicon nitride (Si3N4) |
| `tungsten-carbide` | Tungsten carbide (WC cermet/tool) |
| `glass-borosilicate` | Borosilicate glass (e.g. Pyrex class) |
| `glass-soda-lime` | Soda-lime glass |
| `quartz` | Fused quartz / silica glass |
| `porcelain` | Porcelain / technical ceramic |
| `macor` | Macor machinable glass-ceramic |

### composites/ (10)

| Name | Description |
|------|-------------|
| `cfrp` | Carbon-fiber reinforced polymer (CFRP) |
| `gfrp` | Glass-fiber reinforced polymer (GFRP) |
| `g10-fr4` | G10 / FR-4 epoxy-glass laminate |
| `kevlar-epoxy` | Aramid (Kevlar) epoxy composite |
| `carbon-peek` | Carbon-fiber PEEK composite |
| `honeycomb-aluminum` | Aluminum honeycomb core sandwich |
| `plywood` | Structural plywood |
| `mdf` | Medium-density fiberboard (MDF) |
| `osb` | Oriented strand board (OSB) |
| `particle-board` | Particle board |

### other/ (12)

| Name | Description |
|------|-------------|
| `wood-hardwood` | Hardwood (general structural stock) |
| `wood-softwood` | Softwood (general structural stock) |
| `cork` | Cork (gaskets, damping) |
| `leather` | Leather (straps, seals class) |
| `paper-phenolic` | Paper-phenolic laminate |
| `graphite` | Graphite (electrodes, dry lube) |
| `neodymium` | Neodymium magnet alloy (NdFeB class) |
| `ferrite` | Ferrite ceramic magnet material |
| `concrete` | Concrete (structural bulk) |
| `granite` | Granite (machine bases, metrology) |
| `marble` | Marble (stone stock) |
| `air` | Air (void / ambient fluid reference) |

**Total: 119 materials** with descriptive/physical/mechanical/electrical/thermal/element data where applicable.
