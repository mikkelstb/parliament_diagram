package parliament

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"unicode/utf8"

	"golang.org/x/image/colornames"
)

const partySymbolBarBadgeGap = 6.0

func (d *SemicircleDiagram) render() error {
	if d.Data == nil {
		return fmt.Errorf("parliament data must not be nil")
	}
	options := d.Options
	seatColorMethod, allocationMethod, err := normalizedSemicircleSeatColorMethod(options.SeatColorMethod, options.SeatAllocationMethod)
	if err != nil {
		return err
	}
	if options.Rows <= 0 {
		return fmt.Errorf("semicircle row count must be positive")
	}
	if options.InnerRadius < 0 || options.SeatRadius <= 0 {
		return fmt.Errorf("semicircle radii must be non-negative and seat radius must be positive")
	}
	if options.AngleDegrees == 0 {
		options.AngleDegrees = 180
	}
	if options.AngleDegrees < 0 || options.AngleDegrees > 360 {
		return fmt.Errorf("semicircle angle must be between 0 and 360 degrees")
	}
	if options.RowSpacing == 0 {
		options.RowSpacing = options.SeatRadius * 2.5
	}
	if options.RowSpacing <= 0 {
		return fmt.Errorf("semicircle row spacing must be positive")
	}

	angle := options.AngleDegrees * math.Pi / 180
	firstAngle := (math.Pi - angle) / 2
	type point struct {
		x     float64
		y     float64
		color color.Color
	}
	points := make([]point, 0)
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	rowSeatCounts := d.calculateSeats()
	rowSeatAngles := semicircleSeatAngles(rowSeatCounts, firstAngle, angle)
	var rowSeatColors [][]color.Color
	if seatColorMethod == SemicircleSeatColorMethodByAngle {
		partySeatCounts, err := directPartySeatCounts(d.Data)
		if err != nil {
			return err
		}
		rowSeatColors = colorsForSeatsByAngle(d.Data, rowSeatCounts, rowSeatAngles, partySeatCounts)
	} else {
		rowSeatColors = colorsForSeatsByRow(d.Data, rowSeatCounts, allocationMethod)
	}
	for row, seatCount := range rowSeatCounts {
		if seatCount == 0 {
			continue
		}
		rowRadius := options.InnerRadius + float64(row)*options.RowSpacing
		for seat := range seatCount {
			seatAngle := rowSeatAngles[row][seat]
			point := point{
				x:     math.Cos(seatAngle) * rowRadius,
				y:     math.Sin(seatAngle) * rowRadius,
				color: rowSeatColors[row][seat],
			}
			points = append(points, point)
			minX = math.Min(minX, point.x)
			minY = math.Min(minY, point.y)
			maxX = math.Max(maxX, point.x)
			maxY = math.Max(maxY, point.y)
		}
	}

	padding := 2 * options.SeatRadius
	if len(points) == 0 {
		minX, minY, maxX, maxY = 0, 0, 0, 0
	}
	contentWidth := maxX - minX + 2*padding
	contentHeight := maxY - minY + 2*padding
	if contentWidth <= 0 {
		contentWidth = 1
	}
	width, err := diagramCanvasWidth(options.DiagramOptions)
	if err != nil {
		return err
	}
	scale := float64(width) / contentWidth
	contentCanvasHeight := max(1, int(math.Ceil(contentHeight*scale)))
	coalitions := []coalitionSummary(nil)
	if options.ShowCoalitions {
		coalitions = d.Data.coalitionSummaries()
	}
	height := contentCanvasHeight + coalitionLegendHeight(len(coalitions))
	if err := d.setCanvasWithScale(options.DiagramOptions, height, scale, (padding-minX)*scale, (padding+maxY)*scale); err != nil {
		return err
	}
	for _, point := range points {
		d.canvas.DrawCircle(point.x, point.y, options.SeatRadius, point.color)
	}
	if err := d.drawCoalitionLegend(coalitions, contentCanvasHeight); err != nil {
		return err
	}
	return nil
}

func semicircleSeatAngles(rowSeatCounts []int, firstAngle, angle float64) [][]float64 {
	angles := make([][]float64, len(rowSeatCounts))
	for row, seatCount := range rowSeatCounts {
		angles[row] = make([]float64, seatCount)
		if seatCount == 1 {
			angles[row][0] = firstAngle + angle/2
			continue
		}
		if seatCount <= 0 {
			continue
		}
		angleInterval := angle / float64(seatCount-1)
		for seat := range seatCount {
			angles[row][seat] = firstAngle + angle - float64(seat)*angleInterval
		}
	}
	return angles
}

func colorsForSeatsByAngle(data *Parliament, rowSeatCounts []int, rowSeatAngles [][]float64, partySeatCounts []int) [][]color.Color {
	type seatPosition struct {
		row   int
		seat  int
		angle float64
	}
	seatCount := 0
	for _, rowSeatCount := range rowSeatCounts {
		seatCount += rowSeatCount
	}
	positions := make([]seatPosition, 0, seatCount)
	for row, seatCount := range rowSeatCounts {
		for seat := range seatCount {
			positions = append(positions, seatPosition{row: row, seat: seat, angle: rowSeatAngles[row][seat]})
		}
	}
	sort.SliceStable(positions, func(i, j int) bool {
		return positions[i].angle > positions[j].angle
	})

	colors := colorsForPartySeatCounts(data, len(positions), partySeatCounts)
	rowColors := make([][]color.Color, len(rowSeatCounts))
	for row, seatCount := range rowSeatCounts {
		rowColors[row] = make([]color.Color, seatCount)
	}
	for i, position := range positions {
		rowColors[position.row][position.seat] = colors[i]
	}
	return rowColors
}

func directPartySeatCounts(data *Parliament) ([]int, error) {
	partySeatCounts := make([]int, len(data.Parties))
	partySeatTotal := 0
	for partyIndex, party := range data.Parties {
		if party.Seats < 0 {
			return nil, fmt.Errorf("party %q has a negative seat count", party.Name)
		}
		partySeatCounts[partyIndex] = party.Seats
		partySeatTotal += party.Seats
	}
	if partySeatTotal > data.Seats {
		return nil, fmt.Errorf("party seat total %d exceeds parliament seat count %d for angle color fill", partySeatTotal, data.Seats)
	}
	if partySeatTotal < data.Seats {
		partySeatCounts = append(partySeatCounts, data.Seats-partySeatTotal)
	}
	return partySeatCounts, nil
}

func (d *BarChartDiagram) render() error {
	if d.Data == nil {
		return fmt.Errorf("parliament data must not be nil")
	}
	options := d.Options
	width, err := diagramCanvasWidth(options.DiagramOptions)
	if err != nil {
		return err
	}
	symbolSize, err := normalizedPartySymbolSize(options.PartySymbolSize)
	if err != nil {
		return err
	}
	symbolFontFamily, err := normalizedPartySymbolFontFamily(options.PartySymbolFontFamily)
	if err != nil {
		return err
	}
	padding := options.Padding
	if padding == 0 {
		padding = 24
	}
	labelHeight := options.LabelHeight
	if labelHeight == 0 {
		labelHeight = 20
	}
	if labelHeight < 0 {
		return fmt.Errorf("bar chart label height must not be negative")
	}
	barWidthRatio := options.BarWidthRatio
	if barWidthRatio == 0 {
		barWidthRatio = 0.65
	}
	if padding < 0 || padding*2 >= float64(width) {
		return fmt.Errorf("bar chart padding must be non-negative and smaller than half the canvas width")
	}
	if barWidthRatio <= 0 || barWidthRatio > 1 {
		return fmt.Errorf("bar width ratio must be greater than 0 and at most 1")
	}
	chartWidth := float64(width) - 2*padding
	partyIndexes := d.Data.orderedPartyIndexes()
	slotWidth, barWidth := 0.0, 0.0
	if len(partyIndexes) > 0 {
		slotWidth = chartWidth / float64(len(partyIndexes))
		barWidth = slotWidth * barWidthRatio
	}
	badgeSize := 0.0
	symbolFontSize := symbolSize
	if options.ShowPartySymbols {
		longestSymbol := ""
		for _, partyIndex := range partyIndexes {
			symbol := d.Data.Parties[partyIndex].Symbol
			if utf8.RuneCountInString(symbol) > utf8.RuneCountInString(longestSymbol) {
				longestSymbol = symbol
			}
		}
		if longestSymbol != "" {
			badgeSize = min(partySymbolBadgeSize(longestSymbol, symbolSize), barWidth)
			symbolFontSize = partySymbolFontSizeForWidth(longestSymbol, symbolSize, badgeSize)
			labelHeight = max(labelHeight, badgeSize+2*partySymbolBarBadgeGap)
		}
	}
	barHeight := options.MaxHeight
	if barHeight == 0 {
		barHeight = max(80, chartWidth*0.6)
	}
	if barHeight < 0 {
		return fmt.Errorf("bar chart maximum height must not be negative")
	}
	contentCanvasHeight := max(1, int(math.Ceil(barHeight+labelHeight+2*padding)))
	coalitions := []coalitionSummary(nil)
	if options.ShowCoalitions {
		coalitions = d.Data.coalitionSummaries()
	}
	legendHeight := coalitionLegendHeight(len(coalitions))
	height := contentCanvasHeight + legendHeight
	if err := d.setCanvas(options.DiagramOptions, height); err != nil {
		return err
	}
	d.canvas.scale = 1
	d.canvas.originX = 0
	d.canvas.originY = float64(height)
	if len(partyIndexes) == 0 {
		return nil
	}

	maxSeats := 0
	for _, partyIndex := range partyIndexes {
		party := d.Data.Parties[partyIndex]
		maxSeats = max(maxSeats, party.Seats)
	}
	if maxSeats < 1 {
		maxSeats = 1
	}

	baseline := padding + labelHeight
	for i, partyIndex := range partyIndexes {
		party := d.Data.Parties[partyIndex]
		partyColor := party.Color
		if partyColor == nil {
			partyColor = colornames.Grey
		}
		bar := math.Max(0, float64(party.Seats)/float64(maxSeats)*barHeight)
		x := padding + float64(i)*slotWidth + (slotWidth-barWidth)/2
		if err := d.canvas.DrawRectangle(x, baseline, barWidth, bar, partyColor); err != nil {
			return err
		}

		if options.ShowPartySymbols && party.Symbol != "" {
			badgeX := x + (barWidth-badgeSize)/2
			badgeY := padding + (labelHeight-badgeSize)/2
			if err := d.canvas.DrawRectangle(badgeX, badgeY, badgeSize, badgeSize, partyColor); err != nil {
				return err
			}
			fontSize := symbolFontSize
			textY := badgeY + badgeSize/2 - fontSize*0.3 - 0.1
			if symbolFontFamily != "sans-serif" {
				if err := d.canvas.DrawTextWithFamily(badgeX+badgeSize/2, textY, party.Symbol, color.White, fontSize, symbolFontFamily); err != nil {
					return err
				}
			} else if fontSize == 13 {
				if err := d.canvas.DrawText(badgeX+badgeSize/2, textY, party.Symbol, color.White); err != nil {
					return err
				}
			} else {
				if err := d.canvas.DrawTextSize(badgeX+badgeSize/2, textY, party.Symbol, color.White, fontSize); err != nil {
					return err
				}
			}
			continue
		}

		label := party.Abbrev
		if label == "" {
			label = party.Symbol
		}
		if label == "" {
			label = party.Name
		}
		if err := d.canvas.DrawText(x+barWidth/2, padding+13, label, color.Black); err != nil {
			return err
		}
	}
	return d.drawCoalitionLegend(coalitions, 0)
}

func (d *RectangularSeatingDiagram) render() error {
	if d.Data == nil {
		return fmt.Errorf("parliament data must not be nil")
	}
	options := d.Options
	allocationMethod, err := normalizedSeatAllocationMethod(options.SeatAllocationMethod)
	if err != nil {
		return err
	}
	seatRadius := options.SeatRadius
	if seatRadius == 0 {
		seatRadius = 10
	}
	if seatRadius < 0 {
		return fmt.Errorf("rectangular seat radius must be positive")
	}
	if options.Rows < 0 {
		return fmt.Errorf("rectangular row count must not be negative")
	}
	rows := options.Rows
	if rows == 0 && d.Data.Seats > 0 {
		rows = int(math.Ceil(math.Sqrt(float64(d.Data.Seats))))
	}
	spacing := options.Spacing
	if spacing == 0 {
		spacing = seatRadius * 2.5
	}
	if spacing <= 0 {
		return fmt.Errorf("rectangular seat spacing must be positive")
	}
	coalitions := []coalitionSummary(nil)
	if options.ShowCoalitions {
		coalitions = d.Data.coalitionSummaries()
	}
	legendHeight := coalitionLegendHeight(len(coalitions))
	if d.Data.Seats <= 0 {
		if err := d.setCanvas(options.DiagramOptions, 1+legendHeight); err != nil {
			return err
		}
		return d.drawCoalitionLegend(coalitions, 1)
	}

	rows = min(rows, d.Data.Seats)
	columns := (d.Data.Seats + rows - 1) / rows
	maxX := float64(columns-1) * spacing
	maxY := float64(rows-1) * spacing
	padding := 3 * seatRadius
	contentWidth := maxX + 2*padding
	contentHeight := maxY + 2*padding
	if contentWidth <= 0 {
		contentWidth = 1
	}

	width, err := diagramCanvasWidth(options.DiagramOptions)
	if err != nil {
		return err
	}
	scale := float64(width) / contentWidth
	contentCanvasHeight := max(1, int(math.Ceil(contentHeight*scale)))
	height := contentCanvasHeight + legendHeight
	if err := d.setCanvasWithScale(options.DiagramOptions, height, scale, padding*scale, (padding+maxY)*scale); err != nil {
		return err
	}
	seatColors := colorsForSeats(d.Data, d.Data.Seats, allocationMethod)
	for seat, seatColor := range seatColors {
		x := float64(seat%columns) * spacing
		y := maxY - float64(seat/columns)*spacing
		d.canvas.DrawCircle(x, y, seatRadius, seatColor)
	}
	return d.drawCoalitionLegend(coalitions, contentCanvasHeight)
}

func colorsForSeats(data *Parliament, seatCount int, method SeatAllocationMethod) []color.Color {
	partySeats := data.allocatePartySeats(seatCount, method)
	return colorsForPartySeatCounts(data, seatCount, partySeats)
}

func colorsForPartySeatCounts(data *Parliament, seatCount int, partySeats []int) []color.Color {
	partyIndexes := data.orderedPartyIndexes()
	colors := make([]color.Color, 0, seatCount)
	for _, partyIndex := range partyIndexes {
		party := data.Parties[partyIndex]
		partyColor := party.Color
		if partyColor == nil {
			partyColor = colornames.Grey
		}
		for range partySeats[partyIndex] {
			colors = append(colors, partyColor)
		}
	}
	if len(partySeats) > len(data.Parties) {
		for range partySeats[len(data.Parties)] {
			colors = append(colors, colornames.Grey)
		}
	}
	for len(colors) < seatCount {
		colors = append(colors, colornames.Grey)
	}
	return colors
}

func colorsForSeatsByRow(data *Parliament, rowSeatCounts []int, method SeatAllocationMethod) [][]color.Color {
	partySeatTotal := 0
	weights := make([]int, len(data.Parties))
	colors := make([]color.Color, len(data.Parties))
	for i, party := range data.Parties {
		if party.Seats > 0 {
			weights[i] = party.Seats
			partySeatTotal += party.Seats
		}
		colors[i] = party.Color
		if colors[i] == nil {
			colors[i] = colornames.Grey
		}
	}
	othersSeats := data.Seats - partySeatTotal
	othersIndex := -1
	if othersSeats > 0 {
		othersIndex = len(weights)
		weights = append(weights, othersSeats)
		colors = append(colors, colornames.Grey)
	}
	allocated := make([]int, len(weights))
	partyIndexes := data.orderedPartyIndexes()
	rows := make([][]color.Color, len(rowSeatCounts))
	for rowIndex, rowSeatCount := range rowSeatCounts {
		rowAllocation := make([]int, len(weights))
		for range rowSeatCount {
			partyIndex := nextPartyByAllocationMethod(weights, allocated, method)
			if partyIndex < 0 {
				break
			}
			allocated[partyIndex]++
			rowAllocation[partyIndex]++
		}
		rowColors := make([]color.Color, 0, rowSeatCount)
		for _, partyIndex := range partyIndexes {
			for range rowAllocation[partyIndex] {
				rowColors = append(rowColors, colors[partyIndex])
			}
		}
		if othersIndex >= 0 {
			for range rowAllocation[othersIndex] {
				rowColors = append(rowColors, colornames.Grey)
			}
		}
		for len(rowColors) < rowSeatCount {
			rowColors = append(rowColors, colornames.Grey)
		}
		rows[rowIndex] = rowColors
	}
	return rows
}
