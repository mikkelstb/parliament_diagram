package parliament

import (
	"fmt"
	"io"
	"math"
	"sort"

	"golang.org/x/image/colornames"
)

// Diagram is a rendered view of shared parliament data.
type Diagram interface {
	AsFile(filename string) error
	AsReader() (io.Reader, error)
}

// DiagramOptions contains settings shared by all diagram layouts.
type DiagramOptions struct {
	Width                int
	Renderer             Renderer
	ShowCoalitions       bool
	SeatAllocationMethod SeatAllocationMethod
}

// SeatAllocationMethod selects how seats are apportioned among parties.
type SeatAllocationMethod string

const (
	SeatAllocationSainteLague SeatAllocationMethod = "sainte-lague"
	SeatAllocationDHondt      SeatAllocationMethod = "dhondt"
)

// SemicircleOptions controls the semicircular seating layout.
type SemicircleOptions struct {
	DiagramOptions
	Rows            int
	InnerRadius     float64
	SeatRadius      float64
	RowSpacing      float64
	AngleDegrees    float64
	SeatColorMethod SemicircleSeatColorMethod
}

// SemicircleSeatColorMethod selects how party colors are assigned to seats.
type SemicircleSeatColorMethod string

const (
	SemicircleSeatColorMethodSainteLague SemicircleSeatColorMethod = "sainte-lague"
	SemicircleSeatColorMethodDHondt      SemicircleSeatColorMethod = "dhondt"
	SemicircleSeatColorMethodByAngle     SemicircleSeatColorMethod = "angle"
)

// BarChartOptions controls the party bar chart layout.
type BarChartOptions struct {
	DiagramOptions
	MaxHeight             float64
	Padding               float64
	LabelHeight           float64
	BarWidthRatio         float64
	ShowPartySymbols      bool
	PartySymbolSize       float64
	PartySymbolFontFamily string
}

// RectangularSeatingOptions controls the rectangular seating layout.
type RectangularSeatingOptions struct {
	DiagramOptions
	Rows       int
	SeatRadius float64
	Spacing    float64
}

// CoalitionSeatingOptions controls the rectangular seating grids per coalition.
type CoalitionSeatingOptions struct {
	DiagramOptions
	Rows                    int
	SeatsPerRow             int
	SeatRadius              float64
	Spacing                 float64
	CoalitionGap            float64
	HeaderHeight            float64
	HideCoalitionBackground bool
	ShowPartySymbols        bool
	PartySymbolSize         float64
	PartySymbolFontFamily   string
}

// SemicircleDiagram renders seats arranged in curved rows.
type SemicircleDiagram struct {
	diagramOutput
	Data    *Parliament
	Options SemicircleOptions
}

// BarChartDiagram renders one vertical bar for each party.
type BarChartDiagram struct {
	diagramOutput
	Data    *Parliament
	Options BarChartOptions
}

// RectangularSeatingDiagram renders seats in a row-and-column grid.
type RectangularSeatingDiagram struct {
	diagramOutput
	Data    *Parliament
	Options RectangularSeatingOptions
}

// CoalitionSeatingDiagram renders a rectangular seat grid for each coalition.
type CoalitionSeatingDiagram struct {
	diagramOutput
	Data    *Parliament
	Options CoalitionSeatingOptions
}

func normalizedPartySymbolSize(size float64) (float64, error) {
	if math.IsNaN(size) || math.IsInf(size, 0) || (size != 0 && (size < 8 || size > 64)) {
		return 0, fmt.Errorf("party symbol size must be 0 (default) or between 8 and 64")
	}
	if size == 0 {
		return 13, nil
	}
	return size, nil
}

func normalizedPartySymbolFontFamily(fontFamily string) (string, error) {
	switch fontFamily {
	case "", "sans-serif":
		return "sans-serif", nil
	case "serif", "monospace":
		return fontFamily, nil
	default:
		return "", fmt.Errorf("party symbol font must be one of: sans-serif, serif, monospace")
	}
}

func normalizedSeatAllocationMethod(method SeatAllocationMethod) (SeatAllocationMethod, error) {
	switch method {
	case "", SeatAllocationSainteLague:
		return SeatAllocationSainteLague, nil
	case SeatAllocationDHondt:
		return method, nil
	default:
		return "", fmt.Errorf("seat allocation method must be one of: sainte-lague, dhondt")
	}
}

func normalizedSemicircleSeatColorMethod(method SemicircleSeatColorMethod, fallback SeatAllocationMethod) (SemicircleSeatColorMethod, SeatAllocationMethod, error) {
	if method == "" {
		allocationMethod, err := normalizedSeatAllocationMethod(fallback)
		if err != nil {
			return "", "", err
		}
		if allocationMethod == SeatAllocationDHondt {
			return SemicircleSeatColorMethodDHondt, allocationMethod, nil
		}
		return SemicircleSeatColorMethodSainteLague, allocationMethod, nil
	}
	switch method {
	case SemicircleSeatColorMethodSainteLague:
		return method, SeatAllocationSainteLague, nil
	case SemicircleSeatColorMethodDHondt:
		return method, SeatAllocationDHondt, nil
	case SemicircleSeatColorMethodByAngle:
		return method, SeatAllocationSainteLague, nil
	default:
		return "", "", fmt.Errorf("semicircle seat color method must be one of: sainte-lague, dhondt, angle")
	}
}

type diagramOutput struct {
	renderer   Renderer
	canvas     Canvas
	renderFunc func() error
}

// NewSemicircleDiagram creates a semicircular seating diagram.
func NewSemicircleDiagram(data *Parliament, options SemicircleOptions) *SemicircleDiagram {
	diagram := &SemicircleDiagram{Data: data, Options: options}
	diagram.renderFunc = diagram.render
	return diagram
}

// NewBarChartDiagram creates a party bar chart.
func NewBarChartDiagram(data *Parliament, options BarChartOptions) *BarChartDiagram {
	diagram := &BarChartDiagram{Data: data, Options: options}
	diagram.renderFunc = diagram.render
	return diagram
}

// NewRectangularSeatingDiagram creates a rectangular seating diagram.
func NewRectangularSeatingDiagram(data *Parliament, options RectangularSeatingOptions) *RectangularSeatingDiagram {
	diagram := &RectangularSeatingDiagram{Data: data, Options: options}
	diagram.renderFunc = diagram.render
	return diagram
}

// NewCoalitionSeatingDiagram creates rectangular seating grids per coalition.
func NewCoalitionSeatingDiagram(data *Parliament, options CoalitionSeatingOptions) *CoalitionSeatingDiagram {
	diagram := &CoalitionSeatingDiagram{Data: data, Options: options}
	diagram.renderFunc = diagram.render
	return diagram
}

func (d *diagramOutput) AsFile(filename string) error {
	if d.renderFunc == nil {
		return fmt.Errorf("diagram is not configured")
	}
	if err := d.renderFunc(); err != nil {
		return err
	}
	return d.canvas.Save(filename)
}

func (d *diagramOutput) AsReader() (io.Reader, error) {
	if d.renderFunc == nil {
		return nil, fmt.Errorf("diagram is not configured")
	}
	if err := d.renderFunc(); err != nil {
		return nil, err
	}
	return d.canvas.Reader()
}

func (d *diagramOutput) setCanvas(options DiagramOptions, height int) error {
	width, err := diagramCanvasWidth(options)
	if err != nil {
		return err
	}
	renderer := options.Renderer
	if renderer == nil {
		renderer = NewPNGRenderer()
	}
	if height < 1 {
		height = 1
	}
	d.renderer = renderer
	d.canvas = *newCanvas(width, height, renderer)
	return nil
}

func diagramCanvasWidth(options DiagramOptions) (int, error) {
	width := options.Width
	if width == 0 {
		width = 800
	}
	if width < 1 {
		return 0, fmt.Errorf("canvas width must be positive")
	}
	return width, nil
}

func (d *diagramOutput) setCanvasWithScale(options DiagramOptions, height int, scale, originX, originY float64) error {
	if err := d.setCanvas(options, height); err != nil {
		return err
	}
	d.canvas.scale = scale
	d.canvas.originX = originX
	d.canvas.originY = originY
	return nil
}

type coalitionSummary struct {
	Coalition Coalition
	Seats     int
	members   int
}

func (p *Parliament) coalitionSummaries() []coalitionSummary {
	summaries := make([]coalitionSummary, 0, len(p.Coalitions))
	coalitionIndexes := make(map[CoalitionID]int, len(p.Coalitions))
	for _, coalition := range p.Coalitions {
		if coalition.ID == NoCoalition {
			continue
		}
		coalitionIndexes[coalition.ID] = len(summaries)
		summaries = append(summaries, coalitionSummary{Coalition: coalition})
	}
	for _, party := range p.Parties {
		if index, exists := coalitionIndexes[party.CoalitionID]; exists {
			summaries[index].members++
			summaries[index].Seats += max(0, party.Seats)
		}
	}

	visible := summaries[:0]
	for _, summary := range summaries {
		if summary.members > 0 {
			visible = append(visible, summary)
		}
	}
	sort.SliceStable(visible, func(i, j int) bool {
		return visible[i].Coalition.Order < visible[j].Coalition.Order
	})
	return visible
}

func coalitionLegendHeight(count int) int {
	if count == 0 {
		return 0
	}
	return 8 + count*20
}

func (d *diagramOutput) drawCoalitionLegend(summaries []coalitionSummary, yTop int) error {
	if len(summaries) == 0 {
		return nil
	}
	rectangles, ok := d.renderer.(RectangleRenderer)
	if !ok {
		return fmt.Errorf("renderer %T does not support coalition legend rectangles", d.renderer)
	}
	text, ok := d.renderer.(LeftTextRenderer)
	if !ok {
		return fmt.Errorf("renderer %T does not support left-aligned coalition legend text", d.renderer)
	}

	for i, summary := range summaries {
		name := summary.Coalition.Name
		if name == "" {
			name = fmt.Sprintf("Coalition %d", summary.Coalition.ID)
		}
		label := fmt.Sprintf("%s (%d seats)", name, summary.Seats)
		coalitionColor := summary.Coalition.Color
		if coalitionColor == nil {
			coalitionColor = colornames.Grey
		}
		y := float64(yTop + 4 + i*20)
		rectangles.DrawRectangle(12, y, 12, 10, coalitionColor)
		text.DrawTextLeft(30, y+11, label, colornames.Black)
	}
	return nil
}

func (d *SemicircleDiagram) calculateSeats() []int {
	rows := d.Options.Rows
	if rows <= 0 {
		return nil
	}

	seatsByRow := make([]int, rows)
	if d.Data.Seats <= 0 {
		return seatsByRow
	}

	rowSpacing := d.Options.RowSpacing
	if rowSpacing == 0 {
		rowSpacing = d.Options.SeatRadius * 2.5
	}
	angleDegrees := d.Options.AngleDegrees
	if angleDegrees == 0 {
		angleDegrees = 180
	}
	angle := angleDegrees * math.Pi / 180
	lengths := make([]float64, rows)
	var totalLength float64
	for row := range lengths {
		radius := d.Options.InnerRadius + float64(row)*rowSpacing
		lengths[row] = radius * angle
		totalLength += lengths[row]
	}
	if totalLength <= 0 {
		return seatsByRow
	}

	type remainder struct {
		row      int
		fraction float64
	}
	remainders := make([]remainder, rows)
	allocated := 0
	for row, length := range lengths {
		exact := float64(d.Data.Seats) * length / totalLength
		seatsByRow[row] = int(math.Floor(exact))
		allocated += seatsByRow[row]
		remainders[row] = remainder{row: row, fraction: exact - float64(seatsByRow[row])}
	}

	sort.SliceStable(remainders, func(i, j int) bool {
		return remainders[i].fraction > remainders[j].fraction
	})
	for i := 0; i < d.Data.Seats-allocated; i++ {
		seatsByRow[remainders[i].row]++
	}
	return seatsByRow
}
