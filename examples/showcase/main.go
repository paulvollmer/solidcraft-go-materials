// Showcase builds one box for every material in this module and assigns
// that material to the box. A note on the top face names the material.
// Categories sit in separate rows: metals, polymers, ceramics,
// composites, then other.
package main

import (
	"fmt"
	"log"
	"strings"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go-materials/ceramics"
	"github.com/paulvollmer/solidcraft-go-materials/composites"
	"github.com/paulvollmer/solidcraft-go-materials/metals"
	"github.com/paulvollmer/solidcraft-go-materials/other"
	"github.com/paulvollmer/solidcraft-go-materials/polymers"
	"github.com/paulvollmer/solidcraft-go/commands/material"
	"github.com/paulvollmer/solidcraft-go/commands/note"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"
)

const (
	boxSize = 20.0 // mm
	gap     = 16.0 // mm between boxes, and between category rows
	columns = 10
)

func main() {
	show := showcase()
	if err := design.Build(show, "showcase.sc"); err != nil {
		log.Fatal(err)
	}

	if err := sc.Render(show, "showcase.png", &sc.RenderOptions{Width: 1024, Height: 768}); err != nil {
		log.Fatal(err)
	}
}

func showcase() *design.Design {
	part := design.NewDesign()
	var count int
	var y float64
	for _, group := range [][]material.Create{
		metalMaterials(),
		polymerMaterials(),
		ceramicMaterials(),
		compositeMaterials(),
		otherMaterials(),
	} {
		part, count, y = place(part, group, count, y)
	}

	return part
}

// place adds one box per material. count is the number of boxes already
// placed, y is the next free row origin. The returned y leaves one extra
// gap so the next category starts on its own row.
func place(part *design.Design, materials []material.Create, count int, y0 float64) (*design.Design, int, float64) {
	pitch := boxSize + gap
	for i, m := range materials {
		// material.create refuses a name that matches a built-in, ignoring letter case.
		if builtinMaterial(m.Name) {
			m.Name = m.Name + " (library)"
		}
		col := i % columns
		row := i / columns
		body := fmt.Sprintf("Box%d", count+i+1)
		x := float64(col) * pitch
		y := y0 + float64(row)*pitch
		part = part.
			MaterialCreate(m).
			SolidBox(solid.Box{
				Name:     body,
				BodyName: body,
				Corner:   sc.Pt3MM(x, y, 0),
				Length:   sc.MM(boxSize),
				Width:    sc.MM(boxSize),
				Height:   sc.MM(boxSize),
			}).
			MaterialAssign(material.Assign{
				Bodies:   sc.Names(body),
				Material: m.Name,
			}).
			NoteAdd(note.Add{
				Text:   m.Name,
				Anchor: sc.Pt3MM(x+boxSize/2, y+boxSize/2, boxSize),
			})
	}
	rows := (len(materials) + columns - 1) / columns
	return part, count + len(materials), y0 + float64(rows)*pitch + gap
}

func builtinMaterial(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "default", "steel", "stainless steel", "aluminum", "brass", "copper",
		"titanium", "cast iron", "abs plastic", "pla", "nylon", "polycarbonate",
		"oak", "glass":
		return true
	default:
		return false
	}
}

func metalMaterials() []material.Create {
	return []material.Create{
		metals.Aluminum2024(),
		metals.Aluminum5052(),
		metals.Aluminum5083(),
		metals.Aluminum6061(),
		metals.Aluminum6063(),
		metals.Aluminum6082(),
		metals.Aluminum7075(),
		metals.AluminumCastA356(),
		metals.BrassC360(),
		metals.BrassCuZn37(),
		metals.BronzeBearing(),
		metals.BronzePhosphor(),
		metals.CastIronDuctile(),
		metals.CastIronGjs40015(),
		metals.CastIronGjl250(),
		metals.CastIronGray(),
		metals.CopperBeryllium(),
		metals.CopperC110(),
		metals.Gold(),
		metals.HastelloyC276(),
		metals.Inconel718(),
		metals.Invar36(),
		metals.Lead(),
		metals.MagnesiumAz31(),
		metals.Molybdenum(),
		metals.Nickel200(),
		metals.Silver(),
		metals.Stainless174Ph(),
		metals.Stainless303(),
		metals.Stainless304(),
		metals.Stainless316(),
		metals.Stainless410(),
		metals.Steel1018(),
		metals.Steel1045(),
		metals.Steel4130(),
		metals.Steel4140(),
		metals.Steel42Crmo4Qt(),
		metals.SteelA2Tool(),
		metals.SteelApi5LX52(),
		metals.SteelApi5LX65(),
		metals.SteelC45Qt(),
		metals.SteelD2Tool(),
		metals.SteelMildA36(),
		metals.SteelS235(),
		metals.SteelS275(),
		metals.SteelS355(),
		metals.SteelS460N(),
		metals.SteelSa106B(),
		metals.SteelSa387Gr11Cl2(),
		metals.SteelSa387Gr22Cl2(),
		metals.SteelSa516Gr70(),
		metals.SteelSpring(),
		metals.Tin(),
		metals.TitaniumGrade2(),
		metals.TitaniumGrade5(),
		metals.Tungsten(),
		metals.Zinc(),
	}
}

func polymerMaterials() []material.Create {
	return []material.Create{
		polymers.Abs(),
		polymers.AcrylicPmma(),
		polymers.Asa(),
		polymers.Epoxy(),
		polymers.NylonPa12(),
		polymers.NylonPa6(),
		polymers.NylonPa66(),
		polymers.Pbt(),
		polymers.PeHdpe(),
		polymers.PeLdpe(),
		polymers.PeUhmw(),
		polymers.Peek(),
		polymers.PeiUltem(),
		polymers.Petg(),
		polymers.Phenolic(),
		polymers.Pla(),
		polymers.Polycarbonate(),
		polymers.Polyurethane(),
		polymers.PomDelrin(),
		polymers.Pp(),
		polymers.Pps(),
		polymers.Ptfe(),
		polymers.Pvc(),
		polymers.RubberEpdm(),
		polymers.RubberFkm(),
		polymers.RubberNatural(),
		polymers.RubberNbr(),
		polymers.Silicone(),
		polymers.Tpe(),
		polymers.Tpu(),
	}
}

func ceramicMaterials() []material.Create {
	return []material.Create{
		ceramics.Alumina(),
		ceramics.GlassBorosilicate(),
		ceramics.GlassSodaLime(),
		ceramics.Macor(),
		ceramics.Porcelain(),
		ceramics.Quartz(),
		ceramics.SiliconCarbide(),
		ceramics.SiliconNitride(),
		ceramics.TungstenCarbide(),
		ceramics.Zirconia(),
	}
}

func compositeMaterials() []material.Create {
	return []material.Create{
		composites.CarbonPeek(),
		composites.Cfrp(),
		composites.G10Fr4(),
		composites.Gfrp(),
		composites.HoneycombAluminum(),
		composites.KevlarEpoxy(),
		composites.Mdf(),
		composites.Osb(),
		composites.ParticleBoard(),
		composites.Plywood(),
	}
}

func otherMaterials() []material.Create {
	return []material.Create{
		other.Air(),
		other.Concrete(),
		other.Cork(),
		other.Ferrite(),
		other.Granite(),
		other.Graphite(),
		other.Leather(),
		other.Marble(),
		other.Neodymium(),
		other.PaperPhenolic(),
		other.WoodHardwood(),
		other.WoodSoftwood(),
	}
}
