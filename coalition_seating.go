package parliament

import (
	"fmt"
	"image/color"
	"math"
	"unicode/utf8"

	"golang.org/x/image/colornames"
)

type coalitionSeatingBlock struct {
	name  string
	color color.Color
	seats []color.Color
}

func (d *CoalitionSeatingDiagram) render() error {
	if d.Data == nil {
		return fmt.Errorf("parliament data must not be nil")
	}
	options := d.Options
	width, err := diagramCanvasWidth(options.DiagramOptions)
	if err != nil {
		return err
	}
	seatRadius := options.SeatRadius
	if seatRadius == 0 {
		seatRadius = 10
	}
	if seatRadius < 0 {
		return fmt.Errorf("coalition seating seat radius must be positive")
	}
	if options.Rows < 0 {
		return fmt.Errorf("coalition seating row count must not be negative")
	}
	if options.SeatsPerRow < 0 {
		return fmt.Errorf("coalition seating seats per row must not be negative")
	}
	spacing := options.Spacing
	if spacing == 0 {
		spacing = seatRadius * 2.5
	}
	if spacing <= 0 {
		return fmt.Errorf("coalition seating spacing must be positive")
	}
	coalitionGap := options.CoalitionGap
	if coalitionGap == 0 {
		coalitionGap = seatRadius * 2
	}
	if coalitionGap < 0 {
		return fmt.Errorf("coalition seating coalition gap must not be negative")
	}
	headerHeight := options.HeaderHeight
	if headerHeight == 0 {
		headerHeight = 24
	}
	if headerHeight < 0 {
		return fmt.Errorf("coalition seating header height must not be negative")
	}

	blocks := d.seatingBlocks()
	if len(blocks) == 0 {
		return d.setCanvas(options.DiagramOptions, 1)
	}
	totalSeats := 0
	for _, block := range blocks {
		totalSeats += len(block.seats)
	}
	rows := options.Rows
	if options.SeatsPerRow == 0 && rows == 0 {
		rows = int(math.Ceil(math.Sqrt(float64(max(1, totalSeats)))))
	}

	columns := make([]int, len(blocks))
	blockWidths := make([]float64, len(blocks))
	labelWidths := make([]float64, len(blocks))
	gridRows := make([]int, len(blocks))
	padding := seatRadius
	maxRows := 0
	for i, block := range blocks {
		if options.SeatsPerRow > 0 {
			columns[i] = min(options.SeatsPerRow, len(block.seats))
		} else {
			columns[i] = (len(block.seats) + rows - 1) / rows
		}
		gridRows[i] = (len(block.seats) + columns[i] - 1) / columns[i]
		maxRows = max(maxRows, gridRows[i])
		blockWidths[i] = 2*padding + 2*seatRadius + float64(columns[i]-1)*spacing
		label := fmt.Sprintf("%s (%d)", block.name, len(block.seats))
		labelWidths[i] = float64(utf8.RuneCountInString(label)*6 + 8)
	}
	if options.SeatsPerRow == 0 && rows > maxRows {
		maxRows = rows
	}
	scale, err := coalitionSeatingScale(width, blockWidths, labelWidths, coalitionGap, seatRadius)
	if err != nil {
		return err
	}
	chartHeight := headerHeight + 2*padding + 2*seatRadius + float64(maxRows-1)*spacing
	height := max(1, int(math.Ceil((chartHeight+2*seatRadius)*scale)))
	if err := d.setCanvas(options.DiagramOptions, height); err != nil {
		return err
	}
	var rectangles RectangleRenderer
	if !options.HideCoalitionBackground {
		var ok bool
		rectangles, ok = d.renderer.(RectangleRenderer)
		if !ok {
			return fmt.Errorf("renderer %T does not support coalition seating rectangles", d.renderer)
		}
	}
	text, ok := d.renderer.(TextRenderer)
	if !ok {
		return fmt.Errorf("renderer %T does not support coalition seating labels", d.renderer)
	}

	x := seatRadius * scale
	y := seatRadius * scale
	for blockIndex, block := range blocks {
		blockWidth := max(blockWidths[blockIndex]*scale, labelWidths[blockIndex])
		if rectangles != nil {
			rectangles.DrawRectangle(x, y, blockWidth, chartHeight*scale, block.color)
		}

		label := fmt.Sprintf("%s (%d)", block.name, len(block.seats))
		var labelColor color.Color = color.Black
		if !options.HideCoalitionBackground {
			labelColor = contrastingTextColor(block.color)
		}
		text.DrawText(x+blockWidth/2, y+headerHeight*scale*0.7, label, labelColor)

		seatOffset := (blockWidth - blockWidths[blockIndex]*scale) / 2
		topRowSeats := len(block.seats) % columns[blockIndex]
		if topRowSeats == 0 {
			topRowSeats = columns[blockIndex]
		}
		for seatIndex, seatColor := range block.seats {
			var column, row int
			if seatIndex < topRowSeats {
				column = seatIndex
				row = gridRows[blockIndex] - 1
			} else {
				remainingSeatIndex := seatIndex - topRowSeats
				column = remainingSeatIndex % columns[blockIndex]
				row = gridRows[blockIndex] - 2 - remainingSeatIndex/columns[blockIndex]
			}
			seatX := x + seatOffset + (padding+seatRadius+float64(column)*spacing)*scale
			seatY := y + (chartHeight-padding-seatRadius-float64(row)*spacing)*scale
			d.renderer.DrawCircle(seatX, seatY, seatRadius*scale, seatColor)
		}
		x += blockWidth + coalitionGap*scale
	}
	return nil
}

func coalitionSeatingScale(canvasWidth int, blockWidths, labelWidths []float64, coalitionGap, margin float64) (float64, error) {
	minimumWidth := 0.0
	for _, labelWidth := range labelWidths {
		minimumWidth += labelWidth
	}
	if minimumWidth >= float64(canvasWidth) {
		return 0, fmt.Errorf("coalition seating labels do not fit canvas width")
	}

	fits := func(scale float64) bool {
		requiredWidth := 2*margin*scale + float64(len(blockWidths)-1)*coalitionGap*scale
		for i, blockWidth := range blockWidths {
			requiredWidth += max(blockWidth*scale, labelWidths[i])
		}
		return requiredWidth <= float64(canvasWidth)
	}

	low := 0.0
	high := float64(canvasWidth) / (2*margin + float64(len(blockWidths)-1)*coalitionGap)
	for range 64 {
		middle := (low + high) / 2
		if fits(middle) {
			low = middle
		} else {
			high = middle
		}
	}
	return low, nil
}

func (d *CoalitionSeatingDiagram) seatingBlocks() []coalitionSeatingBlock {
	blocks := make([]coalitionSeatingBlock, 0, len(d.Data.Coalitions)+2)
	coalitionIndexes := make(map[CoalitionID]int, len(d.Data.Coalitions))
	for _, summary := range d.Data.coalitionSummaries() {
		name := summary.Coalition.Name
		if name == "" {
			name = fmt.Sprintf("Coalition %d", summary.Coalition.ID)
		}
		blockColor := summary.Coalition.Color
		if blockColor == nil {
			blockColor = colornames.Grey
		}
		coalitionIndexes[summary.Coalition.ID] = len(blocks)
		blocks = append(blocks, coalitionSeatingBlock{name: name, color: blockColor})
	}

	unaffiliated := coalitionSeatingBlock{name: "Unaffiliated", color: colornames.Grey}
	partySeats := d.Data.allocatePartySeats(d.Data.Seats)
	for _, partyIndex := range d.Data.orderedPartyIndexes() {
		party := d.Data.Parties[partyIndex]
		seatCount := partySeats[partyIndex]
		if seatCount <= 0 {
			continue
		}
		partyColor := party.Color
		if partyColor == nil {
			partyColor = colornames.Grey
		}
		block := &unaffiliated
		if coalitionIndex, exists := coalitionIndexes[party.CoalitionID]; exists {
			block = &blocks[coalitionIndex]
		}
		for range seatCount {
			block.seats = append(block.seats, partyColor)
		}
	}
	if len(unaffiliated.seats) > 0 {
		blocks = append(blocks, unaffiliated)
	}

	others := 0
	if len(partySeats) > len(d.Data.Parties) {
		others = partySeats[len(d.Data.Parties)]
	}
	if others > 0 {
		otherSeats := make([]color.Color, others)
		for i := range otherSeats {
			otherSeats[i] = colornames.Grey
		}
		blocks = append(blocks, coalitionSeatingBlock{
			name:  "Others",
			color: colornames.Grey,
			seats: otherSeats,
		})
	}

	visible := blocks[:0]
	for _, block := range blocks {
		if len(block.seats) > 0 {
			visible = append(visible, block)
		}
	}
	return visible
}

func contrastingTextColor(cl color.Color) color.Color {
	nrgba := color.NRGBAModel.Convert(cl).(color.NRGBA)
	luminance := 299*uint32(nrgba.R) + 587*uint32(nrgba.G) + 114*uint32(nrgba.B)
	if luminance >= 128_000 {
		return colornames.Black
	}
	return colornames.White
}
