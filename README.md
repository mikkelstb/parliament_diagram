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

Semicircle options include rows, radii, row spacing, angle, and `SeatColorMethod`. Sainte-Laguë (default) and D’Hondt allocate seats row by row. `SemicircleSeatColorMethodByAngle` instead uses each party's `Seats` value directly and assigns those seats from highest angle downward in configured party order; any remaining chamber seats are grey “Others” seats. Party seat counts must not exceed the chamber size in angle mode. Bar chart options include maximum bar height, padding, label height, bar width ratio, `ShowPartySymbols`, `PartySymbolSize`, and `PartySymbolFontFamily`. Rectangular seating options include rows, seat radius, and spacing. Coalition seating options include seats per row, seat radius, spacing, the gap between coalition grids, and header height. Set `SeatsPerRow` to control how many seats are placed across each coalition grid; chart height grows to fit the resulting rows. The older `Rows` setting remains supported when `SeatsPerRow` is zero. Each coalition gets a separate rectangular grid with party-colored seat circles, aligned at the bottom; colors follow `Party.Order` in reading order, filling each row from left to right and proceeding from top to bottom. An incomplete row appears above the full rows. Set `ShowPartySymbols` to display white party symbols on party-colored square badges below coalition blocks or bars; bar-chart badges are centered below their bar. All badges in a chart use the size needed for its longest symbol, keeping both badge dimensions and text size consistent. `PartySymbolSize` controls their text size (zero defaults to 13), and `PartySymbolFontFamily` selects `sans-serif` (default), `serif`, or `monospace`. The coalition-colored background can be omitted with `HideCoalitionBackground`. Unaffiliated parties and unallocated seats are shown in their own grids. A zero width defaults to 800 pixels; a nil renderer defaults to PNG. Bar charts display the party abbreviation, then symbol, then name below each bar when party-symbol badges are disabled.

Set `Party.Order` to order parties from left to right. Parties in a coalition are placed together according to `Coalition.Order`, then ordered within that coalition by `Party.Order`. Parties without a coalition use their own order. Equal order values preserve insertion order.

Set `DiagramOptions.ShowCoalitions` to display coalition names and combined seat totals. The legend appears above bar charts and below semicircular or rectangular seating charts; in coalition seating diagrams, it controls each block heading.

## Rendering

- `AsFile(filename)` renders the diagram and writes the result to a file.
- `AsReader()` renders the diagram and returns an `io.Reader`.
- Choose PNG or SVG through `DiagramOptions.Renderer` with `NewPNGRenderer()` or `NewSVGRenderer()`. A custom implementation of the `Renderer` interface can also be selected. Bar and coalition seating diagrams require `RectangleRenderer` and `TextRenderer`; coalition legends require `RectangleRenderer` and `LeftTextRenderer`.
- Custom coalition party-symbol sizes require `SizedTextRenderer`. Non-default symbol font families require `FontFamilyTextRenderer`; the built-in SVG renderer supports these families, while PNG supports only the default sans-serif family.

Seating charts use the configured width and scale proportionally to fit, including a margin around the seats. Their height varies with the chart dimensions. Bar charts use the configured width and scale bar heights relative to the party with the most seats.

Rectangular and coalition seating support Sainte-Laguë (the default) and D’Hondt through `DiagramOptions.SeatAllocationMethod`. Semicircle rows receive shares of total seats proportional to their arc length. The semicircle’s Sainte-Laguë and D’Hondt methods allocate continuously across rows, carrying allocations from completed rows forward; colors within each row follow configured party order. The angle method instead uses party seat counts directly and assigns colors by `Party.Order` from highest to lowest seat angle.

## Web preview

Run the local web app from the repository root:

```sh
go run ./cmd/web
```

Then open `http://127.0.0.1:8080` to edit party and coalition data and preview any of the four SVG diagram layouts. Semicircle settings offer Sainte-Laguë row-by-row, D’Hondt row-by-row, or party-order coloring by seat angle (using entered party seat counts directly). Rectangular and coalition seating offer Sainte-Laguë or D’Hondt allocation. Bar and coalition diagrams let you choose the party-symbol font family. Use **Save parliament** to persist a diagram on the server. Each saved parliament gets a UUID URL under `/parliaments/<uuid>` and appears in the saved-parliaments sidebar; saving it again updates that record. Data is stored as JSON files in `data/parliaments` by default. Set `PARLIAMENT_DATA_DIR` to choose another directory.

The browser sends diagram data as JSON to `POST /api/diagrams`, which returns an SVG image. Party and coalition colors use `#RRGGBB` strings. The endpoint limits request size, seat count, party count, coalition count, and canvas width. The web service has no authentication; anyone who can reach it can view, list, and update saved parliaments, so keep it on a trusted network.