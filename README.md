# Parliament

Parliament is a small Go library for generating party diagrams. The same party and seat data can be shown as a semicircular seating chart, a vertical bar chart, or a rectangular seating chart, and exported as PNG or SVG.

## Usage

Create one shared parliament data model, then construct the diagram layout you want. Each diagram has its own options, while width and renderer are configured through the embedded `DiagramOptions`.

```go
package main

import (
	"io"
	"os"

	"github.com/mikkelstb/parliament"
	"golang.org/x/image/colornames"
)

func main() {
	p := parliament.NewParliament(349)

	p.AddParty(parliament.Party{
		Name:  "Example Party",
		Seats: 120,
		Color: colornames.Red,
	})
	p.AddParty(parliament.Party{
		Name:  "Another Party",
		Seats: 90,
		Color: colornames.Blue,
	})

	diagram := parliament.NewSemicircleDiagram(p, parliament.SemicircleOptions{
		DiagramOptions: parliament.DiagramOptions{
			Width:    1000,
			Renderer: parliament.NewSVGRenderer(),
		},
		Rows:         10,
		InnerRadius:  140,
		SeatRadius:   10,
		AngleDegrees: 180,
	})
	if err := diagram.AsFile("parliament.svg"); err != nil {
		panic(err)
	}

	reader, err := diagram.AsReader()
	if err != nil {
		panic(err)
	}
	if _, err := io.Copy(os.Stdout, reader); err != nil {
		panic(err)
	}
}
```

The same data can be used to construct multiple diagrams with independent layout options:

```go
bars := parliament.NewBarChartDiagram(p, parliament.BarChartOptions{
	DiagramOptions: parliament.DiagramOptions{Width: 1000},
	MaxHeight:      500,
	BarWidthRatio:  0.7,
})
seating := parliament.NewRectangularSeatingDiagram(p, parliament.RectangularSeatingOptions{
	Rows:       10,
	SeatRadius: 8,
	Spacing:    22,
})
```

`NewParliament(seats)` creates the shared data model. `NewSemicircleDiagram`, `NewBarChartDiagram`, and `NewRectangularSeatingDiagram` create independent diagram instances. Each instance has its own `AsFile` and `AsReader` methods.

Semicircle options include rows, radii, row spacing, and angle. Bar chart options include maximum bar height, padding, label height, and bar width ratio. Rectangular seating options include rows, seat radius, and spacing. A zero width defaults to 800 pixels; a nil renderer defaults to PNG. Bar charts display the party abbreviation, then symbol, then name below each bar.

## Rendering

- `AsFile(filename)` renders the diagram and writes the result to a file.
- `AsReader()` renders the diagram and returns an `io.Reader`.
- Choose PNG or SVG through `DiagramOptions.Renderer` with `NewPNGRenderer()` or `NewSVGRenderer()`. A custom implementation of the `Renderer` interface can also be selected. To render bar charts with a custom renderer, it must additionally implement `RectangleRenderer` and `TextRenderer`.

Seating charts use the configured width and scale proportionally to fit, including a margin around the seats. Their height varies with the chart dimensions. Bar charts use the configured width and scale bar heights relative to the party with the most seats.

Semicircle rows receive shares of the total seats proportional to their arc length. Seating diagrams distribute party seats using the Sainte-Laguë method and color them in the order parties were added. Any seats remaining after the listed parties' seat totals are counted as grey “Others” seats.