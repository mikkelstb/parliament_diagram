# Parliament

Parliament is a small Go library for generating party diagrams. The same party and seat data can be shown as a semicircular seating chart, a vertical bar chart, a rectangular seating chart, or separate rectangular seating grids per coalition, and exported as PNG or SVG.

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

### SVG output examples

These sample SVGs show each layout generated from the same example parliament data:

<table>
  <tr>
    <td align="center"><strong>Semicircle</strong><br><img src="./examples/semicircle.svg" alt="Semicircular seating diagram" width="400"></td>
    <td align="center"><strong>Bar chart</strong><br><img src="./examples/bar-chart.svg" alt="Party bar chart" width="400"></td>
  </tr>
  <tr>
    <td align="center"><strong>Rectangular seating</strong><br><img src="./examples/rectangular-seating.svg" alt="Rectangular seating diagram" width="400"></td>
    <td align="center"><strong>Coalition seating</strong><br><img src="./examples/coalition-seating.svg" alt="Coalition seating diagram" width="400"></td>
  </tr>
</table>

`NewParliament(seats)` creates the shared data model. `NewSemicircleDiagram`, `NewBarChartDiagram`, `NewRectangularSeatingDiagram`, and `NewCoalitionSeatingDiagram` create independent diagram instances. Each instance has its own `AsFile` and `AsReader` methods.

Semicircle options include rows, radii, row spacing, and angle. Bar chart options include maximum bar height, padding, label height, and bar width ratio. Rectangular seating options include rows, seat radius, and spacing. Coalition seating options include seats per row, seat radius, spacing, the gap between coalition grids, and header height. Set `SeatsPerRow` to control how many seats are placed across each coalition grid; chart height grows to fit the resulting rows. The older `Rows` setting remains supported when `SeatsPerRow` is zero. Each coalition gets a separate rectangular grid with party-colored seat circles, aligned at the bottom; colors follow `Party.Order` in reading order, filling each row from left to right and proceeding from top to bottom. An incomplete row appears above the full rows. The coalition-colored background can be omitted with `HideCoalitionBackground`. Unaffiliated parties and unallocated seats are shown in their own grids. A zero width defaults to 800 pixels; a nil renderer defaults to PNG. Bar charts display the party abbreviation, then symbol, then name below each bar.

Set `Party.Order` to order parties from left to right. Parties in a coalition are placed together according to `Coalition.Order`, then ordered within that coalition by `Party.Order`. Parties without a coalition use their own order. Equal order values preserve insertion order.

Set `DiagramOptions.ShowCoalitions` to display coalition names and combined seat totals. The legend appears above bar charts and below semicircular or rectangular seating charts; coalition seating diagrams label each grid directly.

## Rendering

- `AsFile(filename)` renders the diagram and writes the result to a file.
- `AsReader()` renders the diagram and returns an `io.Reader`.
- Choose PNG or SVG through `DiagramOptions.Renderer` with `NewPNGRenderer()` or `NewSVGRenderer()`. A custom implementation of the `Renderer` interface can also be selected. Bar and coalition seating diagrams require `RectangleRenderer` and `TextRenderer`; coalition legends require `RectangleRenderer` and `LeftTextRenderer`.

Seating charts use the configured width and scale proportionally to fit, including a margin around the seats. Their height varies with the chart dimensions. Bar charts use the configured width and scale bar heights relative to the party with the most seats.

Semicircle rows receive shares of the total seats proportional to their arc length. Seating diagrams distribute party seats using the Sainte-Laguë method and color them in the order parties were added. Any seats remaining after the listed parties' seat totals are counted as grey “Others” seats.