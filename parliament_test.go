package parliament

import (
	"bytes"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/image/colornames"
)

func TestCalculateSeatsProportionalToRowLength(t *testing.T) {
	p := NewParliament(60)
	d := NewSemicircleDiagram(p, SemicircleOptions{
		Rows:        3,
		InnerRadius: 100,
		SeatRadius:  4,
	})

	got := d.calculateSeats()
	want := []int{18, 20, 22}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("calculateSeats() = %v, want %v", got, want)
	}
}

func TestSemicirclePreservesPartySeatCountsAcrossRows(t *testing.T) {
	p := NewParliament(31)
	p.AddParty(Party{Name: "Larger party", Seats: 10, Color: colornames.Red})
	p.AddParty(Party{Name: "Smaller party", Seats: 2, Color: colornames.Blue})
	d := NewSemicircleDiagram(p, SemicircleOptions{
		Rows:        3,
		InnerRadius: 45,
		SeatRadius:  8,
		DiagramOptions: DiagramOptions{
			Renderer: NewSVGRenderer(),
		},
	})

	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(output)
	if got := strings.Count(svg, `fill="#ff0000"`); got != 10 {
		t.Errorf("larger party has %d circles, want 10", got)
	}
	if got := strings.Count(svg, `fill="#0000ff"`); got != 2 {
		t.Errorf("smaller party has %d circles, want 2", got)
	}
	if got := strings.Count(svg, `fill="#808080"`); got != 19 {
		t.Errorf("unallocated seats have %d circles, want 19", got)
	}
}

func TestSemicircleFillsRowsUsingContinuousSainteLagueAllocation(t *testing.T) {
	p := NewParliament(10)
	p.AddParty(Party{Name: "A", Seats: 100, Color: colornames.Red})
	p.AddParty(Party{Name: "B", Seats: 60, Color: colornames.Blue})
	p.AddParty(Party{Name: "C", Seats: 30, Color: colornames.Green})

	got := colorsForSeatsByRow(p, []int{3, 7}, SeatAllocationSainteLague)
	want := [][]color.Color{
		{colornames.Red, colornames.Red, colornames.Blue},
		{colornames.Red, colornames.Red, colornames.Red, colornames.Blue, colornames.Blue, colornames.Green, colornames.Green},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("row colors = %v, want Sainte-Laguë allocations carried across rows: %v", got, want)
	}
}

func TestAllocatePartySeatsUsesSainteLague(t *testing.T) {
	p := NewParliament(0)
	p.Parties = []Party{
		{Name: "A", Seats: 1000},
		{Name: "B", Seats: 600},
		{Name: "C", Seats: 300},
	}

	got := p.allocatePartySeats(7, SeatAllocationSainteLague)
	want := []int{4, 2, 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("allocatePartySeats(7) = %v, want %v", got, want)
	}
}

func TestAllocatePartySeatsFillsRemainderWithOthers(t *testing.T) {
	p := NewParliament(10)
	p.Parties = []Party{
		{Name: "A", Seats: 3},
		{Name: "B", Seats: 3},
	}

	got := p.allocatePartySeats(10, SeatAllocationSainteLague)
	want := []int{3, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("allocatePartySeats(10) = %v, want %v", got, want)
	}
}

func TestSemicircleFillsRowsUsingContinuousDHondtAllocation(t *testing.T) {
	p := NewParliament(10)
	p.AddParty(Party{Name: "A", Seats: 100, Color: colornames.Red})
	p.AddParty(Party{Name: "B", Seats: 60, Color: colornames.Blue})
	p.AddParty(Party{Name: "C", Seats: 30, Color: colornames.Green})

	got := colorsForSeatsByRow(p, []int{3, 7}, SeatAllocationDHondt)
	want := [][]color.Color{
		{colornames.Red, colornames.Red, colornames.Blue},
		{colornames.Red, colornames.Red, colornames.Red, colornames.Red, colornames.Blue, colornames.Blue, colornames.Green},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("row colors = %v, want D’Hondt allocations carried across rows: %v", got, want)
	}
}

func TestSemicircleColorsSeatsByDescendingAngleAndPartyOrder(t *testing.T) {
	p := NewParliament(4)
	p.AddParty(Party{Name: "B", Seats: 1, Order: 2, Color: colornames.Blue})
	p.AddParty(Party{Name: "A", Seats: 3, Order: 1, Color: colornames.Red})

	rowSeatCounts := []int{2, 2}
	rowSeatAngles := semicircleSeatAngles(rowSeatCounts, 0, math.Pi)
	partySeatCounts, err := directPartySeatCounts(p)
	if err != nil {
		t.Fatal(err)
	}
	rowByRow := colorsForSeatsByRow(p, rowSeatCounts, SeatAllocationSainteLague)
	angleOrdered := colorsForSeatsByAngle(p, rowSeatCounts, rowSeatAngles, partySeatCounts)
	wantRowByRow := [][]color.Color{
		{colornames.Red, colornames.Blue},
		{colornames.Red, colornames.Red},
	}
	if !reflect.DeepEqual(rowByRow, wantRowByRow) {
		t.Fatalf("row-by-row colors = %v, want %v", rowByRow, wantRowByRow)
	}
	want := [][]color.Color{
		{colornames.Red, colornames.Red},
		{colornames.Red, colornames.Blue},
	}
	if !reflect.DeepEqual(angleOrdered, want) {
		t.Fatalf("angle-ordered row colors = %v, want party colors assigned by descending angle: %v", angleOrdered, want)
	}
}

func TestDirectPartySeatCountsRejectExcessSeats(t *testing.T) {
	p := NewParliament(3)
	p.AddParty(Party{Name: "A", Seats: 4})

	if _, err := directPartySeatCounts(p); err == nil {
		t.Fatal("expected an error when party seat totals exceed the chamber size")
	}
}

func TestAllocatePartySeatsUsesDHondt(t *testing.T) {
	p := NewParliament(0)
	p.Parties = []Party{
		{Name: "A", Seats: 100},
		{Name: "B", Seats: 60},
		{Name: "C", Seats: 30},
	}

	got := p.allocatePartySeats(10, SeatAllocationDHondt)
	want := []int{6, 3, 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("allocatePartySeats(10, D’Hondt) = %v, want %v", got, want)
	}
}

func TestOrderedPartiesUsesCoalitionAndPartyOrder(t *testing.T) {
	p := NewParliament(4)
	p.AddCoalition(Coalition{ID: 1, Name: "Coalition A", Order: 1})
	p.AddCoalition(Coalition{ID: 2, Name: "Coalition B", Order: 2})
	p.AddParty(Party{ID: 3, Name: "C", CoalitionID: 2, Order: 1})
	p.AddParty(Party{ID: 1, Name: "A", CoalitionID: 1, Order: 2})
	p.AddParty(Party{ID: 2, Name: "B", CoalitionID: 1, Order: 1})
	p.AddParty(Party{ID: 4, Name: "Independent", Order: 3})

	partyIndexes := p.orderedPartyIndexes()
	got := make([]PartyID, len(partyIndexes))
	for i, partyIndex := range partyIndexes {
		got[i] = p.Parties[partyIndex].ID
	}
	want := []PartyID{2, 1, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ordered party IDs = %v, want %v", got, want)
	}
}

func TestDrawColorsSeatsLeftToRightByPartyOrder(t *testing.T) {
	p := NewParliament(4)
	p.AddParty(Party{Name: "A", Seats: 1, Color: colornames.Red})
	p.AddParty(Party{Name: "B", Seats: 1, Color: colornames.Blue})
	d := NewSemicircleDiagram(p, SemicircleOptions{Rows: 1, InnerRadius: 40, SeatRadius: 2})
	if err := d.AsFile(filepath.Join(t.TempDir(), "parliament.png")); err != nil {
		t.Fatal(err)
	}

	image := d.canvas.renderer.(*PNGRenderer).context.Image()
	scale := d.canvas.scale
	y := int(math.Round(d.canvas.originY))
	leftX := int(math.Round(d.canvas.originX - d.Options.InnerRadius*scale))
	assertPixelColor(t, image.At(leftX, y), colornames.Red)

	secondX := int(math.Round(d.canvas.originX - d.Options.InnerRadius*scale/2))
	secondY := int(math.Round(d.canvas.originY - d.Options.InnerRadius*scale*math.Sin(2*math.Pi/3)))
	assertPixelColor(t, image.At(secondX, secondY), colornames.Blue)

	rightX := int(math.Round(d.canvas.originX + d.Options.InnerRadius*scale))
	assertPixelColor(t, image.At(rightX, y), colornames.Grey)
}

func TestDrawColorsFollowArcOrderAbove180Degrees(t *testing.T) {
	p := NewParliament(4)
	p.AddParty(Party{Name: "A", Seats: 1, Color: colornames.Red})
	p.AddParty(Party{Name: "B", Seats: 1, Color: colornames.Blue})
	d := NewSemicircleDiagram(p, SemicircleOptions{
		Rows:         1,
		InnerRadius:  40,
		SeatRadius:   2,
		AngleDegrees: 240,
	})
	if err := d.AsFile(filepath.Join(t.TempDir(), "parliament.png")); err != nil {
		t.Fatal(err)
	}

	image := d.canvas.renderer.(*PNGRenderer).context.Image()
	scale := d.canvas.scale
	leftX := int(math.Round(d.canvas.originX + d.Options.InnerRadius*scale*math.Cos(7*math.Pi/6)))
	leftY := int(math.Round(d.canvas.originY - d.Options.InnerRadius*scale*math.Sin(7*math.Pi/6)))
	assertPixelColor(t, image.At(leftX, leftY), colornames.Red)

	secondX := int(math.Round(d.canvas.originX + d.Options.InnerRadius*scale*math.Cos(13*math.Pi/18)))
	secondY := int(math.Round(d.canvas.originY - d.Options.InnerRadius*scale*math.Sin(13*math.Pi/18)))
	assertPixelColor(t, image.At(secondX, secondY), colornames.Blue)

	rightX := int(math.Round(d.canvas.originX + d.Options.InnerRadius*scale*math.Cos(-math.Pi/6)))
	rightY := int(math.Round(d.canvas.originY - d.Options.InnerRadius*scale*math.Sin(-math.Pi/6)))
	assertPixelColor(t, image.At(rightX, rightY), colornames.Grey)
}

func TestDrawUsesConfiguredWidth(t *testing.T) {
	p := NewParliament(4)
	d := NewSemicircleDiagram(p, SemicircleOptions{
		DiagramOptions: DiagramOptions{Width: 320},
		Rows:           1,
		InnerRadius:    40,
		SeatRadius:     2,
	})
	if err := d.AsFile(filepath.Join(t.TempDir(), "parliament.png")); err != nil {
		t.Fatal(err)
	}

	if d.canvas.Width != 320 {
		t.Fatalf("canvas width = %d, want 320", d.canvas.Width)
	}
}

func TestDrawLeavesSeatRadiusMargin(t *testing.T) {
	p := NewParliament(349)

	p.AddParty(Party{Name: "Vänsterpartiet", Symbol: "V", Abbrev: "V", Color: colornames.Darkred, Seats: 30, CoalitionID: 1})
	p.AddParty(Party{Name: "Miljöpartiet", Symbol: "MP", Abbrev: "MP", Color: colornames.Lightgreen, Seats: 22, CoalitionID: 1})
	p.AddParty(Party{Name: "Socialdemokraterna", Symbol: "S", Abbrev: "S", Color: colornames.Red, Seats: 99, CoalitionID: 1})
	p.AddParty(Party{Name: "Centerpartiet", Symbol: "C", Abbrev: "C", Color: colornames.Green, Seats: 25, CoalitionID: 1})
	p.AddParty(Party{Name: "Liberalerna", Symbol: "L", Abbrev: "L", Color: colornames.Lightblue, Seats: 19, CoalitionID: 2})
	p.AddParty(Party{Name: "Moderaterna", Symbol: "M", Abbrev: "M", Color: colornames.Blue, Seats: 70, CoalitionID: 2})
	p.AddParty(Party{Name: "Kristdemokraterna", Symbol: "KD", Abbrev: "KD", Color: colornames.Navy, Seats: 22, CoalitionID: 2})
	p.AddParty(Party{Name: "Sverigedemokraterna", Symbol: "SD", Abbrev: "SD", Color: colornames.Yellow, Seats: 62, CoalitionID: 2})

	p.AddCoalition(Coalition{ID: 1, Name: "Red-Greens"})
	p.AddCoalition(Coalition{ID: 2, Name: "Tidöcoalition"})

	d := NewRectangularSeatingDiagram(p, RectangularSeatingOptions{Rows: 20, SeatRadius: 10})

	filename := filepath.Join(t.TempDir(), "parliament.png")
	if err := d.AsFile(filename); err != nil {
		t.Fatal(err)
	}

	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	readerData, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	fileData, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readerData, fileData) {
		t.Fatal("returned PNG reader does not match the saved file")
	}

	image := d.canvas.renderer.(*PNGRenderer).context.Image()
	bounds := image.Bounds()
	minX, minY := bounds.Max.X, bounds.Max.Y
	maxX, maxY := bounds.Min.X, bounds.Min.Y
	drawn := false
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := image.At(x, y).RGBA()
			if alpha == 0 {
				continue
			}
			drawn = true
			minX = min(minX, x)
			minY = min(minY, y)
			maxX = max(maxX, x)
			maxY = max(maxY, y)
		}
	}

	if !drawn {
		t.Fatal("Draw() produced no visible circles")
	}
	if minX < 10 || minY < 10 || bounds.Max.X-1-maxX < 10 || bounds.Max.Y-1-maxY < 10 {
		t.Fatalf("drawn circles don't have a 10px margin: image bounds %v, drawn bounds (%d,%d)-(%d,%d)", bounds, minX, minY, maxX, maxY)
	}

	left, top := minX, minY
	right, bottom := bounds.Max.X-1-maxX, bounds.Max.Y-1-maxY
	if left-right > 1 || right-left > 1 || top-bottom > 1 || bottom-top > 1 {
		t.Fatalf("margins are not equal: left=%d top=%d right=%d bottom=%d", left, top, right, bottom)
	}
}

func TestDrawSVG(t *testing.T) {
	p := NewParliament(1)
	p.AddParty(Party{Name: "A", Seats: 1, Color: colornames.Red})
	d := NewSemicircleDiagram(p, SemicircleOptions{
		DiagramOptions: DiagramOptions{Renderer: NewSVGRenderer()},
		Rows:           1,
		InnerRadius:    40,
		SeatRadius:     2,
	})
	filename := filepath.Join(t.TempDir(), "parliament.svg")

	if err := d.AsFile(filename); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `<svg `) || !strings.Contains(string(data), `fill="#ff0000"`) {
		t.Fatalf("SVG output does not contain expected root and party color: %s", data)
	}

	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	readerData, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readerData, data) {
		t.Fatal("returned SVG reader does not match the saved file")
	}
}

func TestDrawBarChart(t *testing.T) {
	p := NewParliament(10)
	p.AddParty(Party{Name: "Alpha Party", Abbrev: "ALP", Seats: 6, Order: 2, Color: colornames.Red})
	p.AddParty(Party{Name: "Beta Party", Symbol: "B", Seats: 4, Order: 1, Color: colornames.Blue})
	d := NewBarChartDiagram(p, BarChartOptions{DiagramOptions: DiagramOptions{Renderer: NewSVGRenderer()}})

	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(data)
	if strings.Count(svg, "<rect ") != 2 {
		t.Fatalf("bar chart has %d bars, want 2", strings.Count(svg, "<rect "))
	}
	if !strings.Contains(svg, ">ALP</text>") || !strings.Contains(svg, ">B</text>") {
		t.Fatalf("bar chart is missing party labels: %s", svg)
	}
	if strings.Index(svg, `fill="#0000ff"`) > strings.Index(svg, `fill="#ff0000"`) {
		t.Fatalf("bar chart did not respect party order: %s", svg)
	}
}

func TestBarChartShowsSquarePartySymbolBadgesBelowBars(t *testing.T) {
	p := NewParliament(14)
	p.AddParty(Party{Name: "Alpha Party", Symbol: "A", Abbrev: "ALP", Seats: 10, Color: colornames.Red})
	p.AddParty(Party{Name: "Beta Party", Symbol: "BB", Abbrev: "BET", Seats: 4, Color: colornames.Blue})
	d := NewBarChartDiagram(p, BarChartOptions{
		DiagramOptions:   DiagramOptions{Width: 400, Renderer: NewSVGRenderer()},
		MaxHeight:        100,
		Padding:          20,
		LabelHeight:      20,
		BarWidthRatio:    0.5,
		ShowPartySymbols: true,
		PartySymbolSize:  17,
	})

	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(output)
	rectangles := regexp.MustCompile(`<rect x="([^"]+)" y="([^"]+)" width="([^"]+)" height="([^"]+)" fill="([^"]+)"`).FindAllStringSubmatch(svg, -1)
	if len(rectangles) != 4 {
		t.Fatalf("bar chart has %d rectangles, want 2 bars and 2 symbol badges: %s", len(rectangles), svg)
	}
	texts := regexp.MustCompile(`<text x="([^"]+)" y="([^"]+)" fill="#ffffff"[^>]*font-size="([^"]+)"[^>]*>([^<]+)</text>`).FindAllStringSubmatch(svg, -1)
	if len(texts) != 2 {
		t.Fatalf("bar chart has %d party symbols, want 2: %s", len(texts), svg)
	}
	for i, wantColor := range []string{"#ff0000", "#0000ff"} {
		bar, badge := rectangles[i*2], rectangles[i*2+1]
		badgeWidth, _ := strconv.ParseFloat(badge[3], 64)
		badgeHeight, _ := strconv.ParseFloat(badge[4], 64)
		wantBadgeSize := 2*17*0.77 + 8
		if math.Abs(badgeWidth-wantBadgeSize) > 0.001 || math.Abs(badgeHeight-wantBadgeSize) > 0.001 {
			t.Errorf("party badge size = %vx%v, want equal %vx%v squares", badgeWidth, badgeHeight, wantBadgeSize, wantBadgeSize)
		}
		if got := badge[5]; got != wantColor {
			t.Errorf("party badge color = %s, want %s", got, wantColor)
		}
		if got, want := texts[i][4], []string{"A", "BB"}[i]; got != want {
			t.Errorf("party symbol = %q, want %q", got, want)
		}
		fontSize, _ := strconv.ParseFloat(texts[i][3], 64)
		if math.Abs(fontSize-17) > 0.001 {
			t.Errorf("font size for %q = %v, want 17 for every symbol", texts[i][4], fontSize)
		}
		barX, _ := strconv.ParseFloat(bar[1], 64)
		barWidth, _ := strconv.ParseFloat(bar[3], 64)
		badgeX, _ := strconv.ParseFloat(badge[1], 64)
		if math.Abs((badgeX+badgeWidth/2)-(barX+barWidth/2)) > 0.001 {
			t.Errorf("party badge is not centered below its bar")
		}
		barY, _ := strconv.ParseFloat(bar[2], 64)
		barHeight, _ := strconv.ParseFloat(bar[4], 64)
		badgeY, _ := strconv.ParseFloat(badge[2], 64)
		if got := badgeY - (barY + barHeight); math.Abs(got-6) > 0.001 {
			t.Errorf("badge is %v pixels below bar, want 6", got)
		}
		textY, _ := strconv.ParseFloat(texts[i][2], 64)
		if want := badgeY + badgeHeight/2 + fontSize*0.3 + 0.1; math.Abs(textY-want) > 0.001 {
			t.Errorf("party symbol baseline y = %v, want vertical center baseline %v", textY, want)
		}
	}
	if !strings.Contains(svg, `font-size="17"`) || !strings.Contains(svg, `>A</text>`) || !strings.Contains(svg, `>BB</text>`) {
		t.Fatalf("bar chart is missing sized party symbols: %s", svg)
	}
}

func TestBarChartDefaultPartySymbolTextIsVerticallyCentered(t *testing.T) {
	p := NewParliament(1)
	p.AddParty(Party{Name: "Alpha", Symbol: "A", Seats: 1, Color: colornames.Red})
	d := NewBarChartDiagram(p, BarChartOptions{
		DiagramOptions:   DiagramOptions{Renderer: NewSVGRenderer()},
		ShowPartySymbols: true,
	})
	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(output)
	rectangles := regexp.MustCompile(`<rect x="[^"]+" y="([^"]+)" width="([^"]+)" height="([^"]+)" fill="#ff0000"`).FindAllStringSubmatch(svg, -1)
	text := regexp.MustCompile(`<text x="[^"]+" y="([^"]+)" fill="#ffffff"[^>]*font-size="13"[^>]*>A</text>`).FindStringSubmatch(svg)
	if len(rectangles) != 2 || len(text) != 2 {
		t.Fatalf("SVG is missing the default-sized symbol badge: %s", svg)
	}
	rect := rectangles[1]
	badgeY, _ := strconv.ParseFloat(rect[1], 64)
	badgeHeight, _ := strconv.ParseFloat(rect[3], 64)
	textY, _ := strconv.ParseFloat(text[1], 64)
	if want := badgeY + badgeHeight/2 + 13*0.3 + 0.1; math.Abs(textY-want) > 0.001 {
		t.Errorf("party symbol baseline y = %v, want vertical center baseline %v", textY, want)
	}
}

func TestDrawBarChartPNG(t *testing.T) {
	p := NewParliament(5)
	p.AddParty(Party{Name: "Alpha", Seats: 5, Color: colornames.Red})
	d := NewBarChartDiagram(p, BarChartOptions{})

	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	image, err := png.Decode(reader)
	if err != nil {
		t.Fatalf("bar chart reader did not return a PNG: %v", err)
	}

	redPixels := 0
	for y := image.Bounds().Min.Y; y < image.Bounds().Max.Y; y++ {
		for x := image.Bounds().Min.X; x < image.Bounds().Max.X; x++ {
			got := color.NRGBAModel.Convert(image.At(x, y)).(color.NRGBA)
			if got.R > 200 && got.G < 50 && got.B < 50 {
				redPixels++
			}
		}
	}
	if redPixels == 0 {
		t.Fatal("bar chart PNG contains no party-colored bar pixels")
	}
}

func TestDiagramInstancesUseIndependentOptions(t *testing.T) {
	p := NewParliament(6)
	p.AddParty(Party{Name: "A", Seats: 3, Color: colornames.Red})
	p.AddParty(Party{Name: "B", Seats: 3, Color: colornames.Blue})
	semi := NewSemicircleDiagram(p, SemicircleOptions{
		DiagramOptions: DiagramOptions{Width: 320},
		Rows:           2,
		InnerRadius:    30,
		SeatRadius:     3,
	})
	bars := NewBarChartDiagram(p, BarChartOptions{
		DiagramOptions: DiagramOptions{Width: 480},
		MaxHeight:      120,
		Padding:        12,
		LabelHeight:    24,
	})

	var diagrams []Diagram = []Diagram{semi, bars}
	for _, diagram := range diagrams {
		if _, err := diagram.AsReader(); err != nil {
			t.Fatal(err)
		}
	}
	if semi.canvas.Width != 320 {
		t.Fatalf("semicircle width = %d, want 320", semi.canvas.Width)
	}
	if bars.canvas.Width != 480 || bars.canvas.Height != 168 {
		t.Fatalf("bar chart dimensions = %dx%d, want 480x168", bars.canvas.Width, bars.canvas.Height)
	}
}

func TestShowCoalitionsAddsLegendToEveryDiagram(t *testing.T) {
	p := NewParliament(3)
	p.AddCoalition(Coalition{ID: 1, Name: "Alliance", Order: 1, Color: colornames.Darkgreen})
	p.AddParty(Party{ID: 1, Name: "A", Seats: 2, CoalitionID: 1, Color: colornames.Red})
	p.AddParty(Party{ID: 2, Name: "B", Seats: 1, Color: colornames.Blue})

	diagrams := []Diagram{
		NewSemicircleDiagram(p, SemicircleOptions{
			DiagramOptions: DiagramOptions{Renderer: NewSVGRenderer(), ShowCoalitions: true},
			Rows:           1,
			InnerRadius:    30,
			SeatRadius:     3,
		}),
		NewBarChartDiagram(p, BarChartOptions{
			DiagramOptions: DiagramOptions{Renderer: NewSVGRenderer(), ShowCoalitions: true},
		}),
		NewRectangularSeatingDiagram(p, RectangularSeatingOptions{
			DiagramOptions: DiagramOptions{Renderer: NewSVGRenderer(), ShowCoalitions: true},
			Rows:           2,
			SeatRadius:     3,
		}),
	}

	for _, diagram := range diagrams {
		reader, err := diagram.AsReader()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "Alliance (2 seats)") {
			t.Fatalf("diagram is missing coalition label: %s", data)
		}
		if !strings.Contains(string(data), `text-anchor="start">Alliance (2 seats)</text>`) {
			t.Fatalf("coalition legend label is not left-aligned: %s", data)
		}
	}
}

func TestCoalitionSeatingRendersSeparateGrids(t *testing.T) {
	p := NewParliament(6)
	p.AddCoalition(Coalition{ID: 1, Name: "Coalition A", Order: 1, Color: colornames.Darkgreen})
	p.AddCoalition(Coalition{ID: 2, Name: "Coalition B", Order: 2, Color: colornames.Darkred})
	p.AddParty(Party{ID: 1, Name: "Alpha", Abbrev: "A", Seats: 2, CoalitionID: 1, Order: 2, Color: colornames.Red})
	p.AddParty(Party{ID: 2, Name: "Beta", Abbrev: "B", Seats: 1, CoalitionID: 1, Order: 1, Color: colornames.Blue})
	p.AddParty(Party{ID: 3, Name: "Gamma", Abbrev: "G", Seats: 3, CoalitionID: 2, Color: colornames.Yellow})
	d := NewCoalitionSeatingDiagram(p, CoalitionSeatingOptions{
		DiagramOptions: DiagramOptions{Width: 400, Renderer: NewSVGRenderer(), ShowCoalitions: true},
		SeatsPerRow:    2,
		SeatRadius:     3,
		Spacing:        8,
		CoalitionGap:   10,
	})

	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(data)
	if count := strings.Count(svg, "<rect "); count != 2 {
		t.Fatalf("coalition seating has %d coalition grids, want 2", count)
	}
	if count := strings.Count(svg, "<circle "); count != p.Seats {
		t.Fatalf("coalition seating has %d seats, want %d", count, p.Seats)
	}
	circles := regexp.MustCompile(`<circle cx="([^"]+)" cy="([^"]+)" r="[^"]+" fill="([^"]+)"`).FindAllStringSubmatch(svg, -1)
	if len(circles) < p.Seats {
		t.Fatalf("coalition seating has too few seat coordinates: %s", svg)
	}
	firstY, err := strconv.ParseFloat(circles[0][2], 64)
	if err != nil {
		t.Fatal(err)
	}
	secondY, err := strconv.ParseFloat(circles[1][2], 64)
	if err != nil {
		t.Fatal(err)
	}
	thirdY, err := strconv.ParseFloat(circles[2][2], 64)
	if err != nil {
		t.Fatal(err)
	}
	if firstY >= secondY {
		t.Fatalf("seat colors were not filled from top to bottom: first seat y=%f, second seat y=%f", firstY, secondY)
	}
	if secondY != thirdY {
		t.Fatalf("seats in the same row have different y coordinates: %f and %f", secondY, thirdY)
	}
	coalitionBBottomY, err := strconv.ParseFloat(circles[4][2], 64)
	if err != nil {
		t.Fatal(err)
	}
	if secondY != coalitionBBottomY {
		t.Fatalf("coalition grids are not aligned at the bottom: first coalition y=%f, next coalition y=%f", secondY, coalitionBBottomY)
	}
	wantColors := []string{"#0000ff", "#ff0000", "#ff0000", "#ffff00", "#ffff00", "#ffff00"}
	for i, wantColor := range wantColors {
		if got := circles[i][3]; got != wantColor {
			t.Fatalf("seat %d color = %s, want %s in reading order", i, got, wantColor)
		}
	}
	firstX, err := strconv.ParseFloat(circles[1][1], 64)
	if err != nil {
		t.Fatal(err)
	}
	secondX, err := strconv.ParseFloat(circles[2][1], 64)
	if err != nil {
		t.Fatal(err)
	}
	if firstX >= secondX {
		t.Fatalf("row seats are not placed from left to right: x=%f then x=%f", firstX, secondX)
	}
	for _, label := range []string{"Coalition A (3)", "Coalition B (3)"} {
		if !strings.Contains(svg, label) {
			t.Fatalf("coalition seating is missing %q: %s", label, svg)
		}
	}

	transparentDiagram := NewCoalitionSeatingDiagram(p, CoalitionSeatingOptions{
		DiagramOptions:          DiagramOptions{Width: 400, Renderer: NewSVGRenderer(), ShowCoalitions: true},
		SeatsPerRow:             2,
		SeatRadius:              3,
		Spacing:                 8,
		CoalitionGap:            10,
		HideCoalitionBackground: true,
	})
	transparentReader, err := transparentDiagram.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	transparentData, err := io.ReadAll(transparentReader)
	if err != nil {
		t.Fatal(err)
	}
	transparentSVG := string(transparentData)
	if strings.Contains(transparentSVG, "<rect ") {
		t.Fatalf("coalition seating drew backgrounds when disabled: %s", transparentSVG)
	}
	if count := strings.Count(transparentSVG, "<circle "); count != p.Seats {
		t.Fatalf("background-free coalition seating has %d seats, want %d", count, p.Seats)
	}
	if !strings.Contains(transparentSVG, `fill="#000000"`) {
		t.Fatalf("background-free coalition labels are not black: %s", transparentSVG)
	}

	pngDiagram := NewCoalitionSeatingDiagram(p, CoalitionSeatingOptions{
		DiagramOptions: DiagramOptions{Width: 400},
		SeatsPerRow:    2,
		SeatRadius:     3,
		Spacing:        8,
		CoalitionGap:   10,
	})
	pngReader, err := pngDiagram.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	image, err := png.Decode(pngReader)
	if err != nil {
		t.Fatalf("coalition seating reader did not return a PNG: %v", err)
	}
	if got := image.Bounds().Dx(); got != 400 {
		t.Fatalf("coalition seating PNG width = %d, want 400", got)
	}
}

func TestCoalitionSeatingShowsCenteredPartySymbolBadges(t *testing.T) {
	p := NewParliament(3)
	p.AddCoalition(Coalition{ID: 1, Name: "Coalition", Color: colornames.Darkgreen})
	p.AddParty(Party{Name: "Alpha", Symbol: "AA", Seats: 2, CoalitionID: 1, Color: colornames.Red})
	p.AddParty(Party{Name: "Beta", Symbol: "B", Seats: 1, CoalitionID: 1, Color: colornames.Blue})
	d := NewCoalitionSeatingDiagram(p, CoalitionSeatingOptions{
		DiagramOptions:          DiagramOptions{Width: 400, Renderer: NewSVGRenderer()},
		SeatsPerRow:             2,
		SeatRadius:              3,
		Spacing:                 8,
		HideCoalitionBackground: true,
		ShowPartySymbols:        true,
	})

	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(data)
	rectangles := regexp.MustCompile(`<rect x="([^"]+)" y="([^"]+)" width="([^"]+)" height="([^"]+)" fill="([^"]+)"`).FindAllStringSubmatch(svg, -1)
	if len(rectangles) != 2 {
		t.Fatalf("party symbol badges = %d, want 2: %s", len(rectangles), svg)
	}
	texts := regexp.MustCompile(`<text x="([^"]+)" y="[^"]+" fill="#ffffff"[^>]*font-size="([^"]+)"[^>]*text-anchor="middle">([^<]+)</text>`).FindAllStringSubmatch(svg, -1)
	if len(texts) != 2 {
		t.Fatalf("white party symbol labels = %d, want 2: %s", len(texts), svg)
	}
	for i, want := range []struct {
		symbol string
		color  string
	}{
		{symbol: "AA", color: "#ff0000"},
		{symbol: "B", color: "#0000ff"},
	} {
		rect := rectangles[i]
		width, _ := strconv.ParseFloat(rect[3], 64)
		height, _ := strconv.ParseFloat(rect[4], 64)
		wantBadgeSize := 2*13*0.77 + 8
		if math.Abs(width-wantBadgeSize) > 0.1 || math.Abs(height-wantBadgeSize) > 0.1 {
			t.Errorf("%s badge size = %vx%v, want equal %vx%v squares", want.symbol, width, height, wantBadgeSize, wantBadgeSize)
		}
		if got := rect[5]; got != want.color {
			t.Errorf("%s badge color = %s, want %s", want.symbol, got, want.color)
		}
		if got := texts[i][3]; got != want.symbol {
			t.Errorf("party symbol = %q, want %q", got, want.symbol)
		}
		fontSize, _ := strconv.ParseFloat(texts[i][2], 64)
		if math.Abs(fontSize-13) > 0.001 {
			t.Errorf("font size for %q = %v, want 13 for every symbol", want.symbol, fontSize)
		}
		rectX, _ := strconv.ParseFloat(rect[1], 64)
		rectWidth, _ := strconv.ParseFloat(rect[3], 64)
		textX, _ := strconv.ParseFloat(texts[i][1], 64)
		if got, wantCenter := textX, rectX+rectWidth/2; math.Abs(got-wantCenter) > 0.001 {
			t.Errorf("%s text center x = %v, want %v", want.symbol, got, wantCenter)
		}
	}
	if strings.Contains(svg, `fill="#006400"`) {
		t.Fatalf("coalition background was drawn while disabled: %s", svg)
	}
}

func TestCoalitionSeatingShowCoalitionsControlsBlockHeadings(t *testing.T) {
	p := NewParliament(2)
	p.AddCoalition(Coalition{ID: 1, Name: "Government"})
	p.AddParty(Party{Name: "Alpha", Symbol: "A", Seats: 2, CoalitionID: 1, Color: colornames.Red})

	render := func(showCoalitions bool) string {
		t.Helper()
		diagram := NewCoalitionSeatingDiagram(p, CoalitionSeatingOptions{
			DiagramOptions: DiagramOptions{Renderer: NewSVGRenderer(), ShowCoalitions: showCoalitions},
			SeatsPerRow:    2,
			SeatRadius:     3,
			Spacing:        8,
		})
		reader, err := diagram.AsReader()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	if svg := render(false); strings.Contains(svg, "Government (2)") {
		t.Fatalf("coalition heading was rendered while ShowCoalitions is false: %s", svg)
	}
	if svg := render(true); !strings.Contains(svg, "Government (2)") {
		t.Fatalf("coalition heading is missing while ShowCoalitions is true: %s", svg)
	}
}

func TestCoalitionSeatingUsesConfiguredPartySymbolSize(t *testing.T) {
	p := NewParliament(1)
	p.AddCoalition(Coalition{ID: 1, Name: "Coalition"})
	p.AddParty(Party{Name: "Alpha", Symbol: "A", Seats: 1, CoalitionID: 1, Color: colornames.Red})

	svgDiagram := NewCoalitionSeatingDiagram(p, CoalitionSeatingOptions{
		DiagramOptions:   DiagramOptions{Renderer: NewSVGRenderer()},
		ShowPartySymbols: true,
		PartySymbolSize:  17,
	})
	reader, err := svgDiagram.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(output)
	if !strings.Contains(svg, `font-size="17"`) || !strings.Contains(svg, `width="24" height="24"`) {
		t.Fatalf("party symbols are not rendered at the configured size: %s", svg)
	}

	pngDiagram := NewCoalitionSeatingDiagram(p, CoalitionSeatingOptions{
		DiagramOptions:   DiagramOptions{Renderer: NewPNGRenderer()},
		ShowPartySymbols: true,
		PartySymbolSize:  17,
	})
	pngReader, err := pngDiagram.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(pngReader); err != nil {
		t.Fatalf("large party symbol PNG could not be decoded: %v", err)
	}
}

func TestDrawRectangularSeatingChart(t *testing.T) {
	p := NewParliament(5)
	p.AddParty(Party{Name: "A", Seats: 3, Color: colornames.Red})
	p.AddParty(Party{Name: "B", Seats: 2, Color: colornames.Blue})
	d := NewRectangularSeatingDiagram(p, RectangularSeatingOptions{
		DiagramOptions: DiagramOptions{Renderer: NewSVGRenderer()},
		Rows:           2,
	})

	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(data), "<circle "); count != p.Seats {
		t.Fatalf("rectangular seating chart has %d seats, want %d", count, p.Seats)
	}
}

func TestAsReaderRendersPNGWithoutFileOutput(t *testing.T) {
	p := NewParliament(1)
	p.AddParty(Party{Name: "A", Seats: 1, Color: colornames.Red})
	d := NewSemicircleDiagram(p, SemicircleOptions{Rows: 1, InnerRadius: 40, SeatRadius: 2})
	reader, err := d.AsReader()
	if err != nil {
		t.Fatal(err)
	}
	readerData, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	image, err := png.Decode(bytes.NewReader(readerData))
	if err != nil {
		t.Fatalf("AsReader() did not return a PNG: %v", err)
	}
	if image.Bounds().Dx() != d.canvas.Width {
		t.Fatalf("PNG width = %d, want %d", image.Bounds().Dx(), d.canvas.Width)
	}
}

func assertPixelColor(t *testing.T, got, want color.Color) {
	t.Helper()
	gotNRGBA := color.NRGBAModel.Convert(got).(color.NRGBA)
	wantNRGBA := color.NRGBAModel.Convert(want).(color.NRGBA)
	if gotNRGBA != wantNRGBA {
		t.Fatalf("pixel color = %#v, want %#v", gotNRGBA, wantNRGBA)
	}
}

func TestFolketing2026RendersAllDiagramTypes(t *testing.T) {

	p := NewParliament(175)
	p.AddParty(Party{Name: "Enhedslisten", Symbol: "Ø", Color: colornames.Darkorange, Seats: 11, CoalitionID: 3})
	p.AddParty(Party{Name: "SF", Symbol: "F", Color: colornames.Darkred, Seats: 20, CoalitionID: 3})
	p.AddParty(Party{Name: "Socialdemokraterne", Symbol: "A", Color: colornames.Red, Seats: 38, CoalitionID: 3})
	p.AddParty(Party{Name: "Alternativet", Symbol: "Å", Color: colornames.Limegreen, Seats: 5, CoalitionID: 3})
	p.AddParty(Party{Name: "Radikale Venstre", Symbol: "B", Color: colornames.Violet, Seats: 10, CoalitionID: 3})
	p.AddParty(Party{Name: "Moderaterne", Symbol: "M", Color: colornames.Purple, Seats: 14, CoalitionID: 2})
	p.AddParty(Party{Name: "Konservative", Symbol: "C", Color: colornames.Darkgreen, Seats: 13, CoalitionID: 1})
	p.AddParty(Party{Name: "Venstre", Symbol: "V", Color: colornames.Blue, Seats: 18, CoalitionID: 1})
	p.AddParty(Party{Name: "Liberal Alliance", Symbol: "I", Color: colornames.Turquoise, Seats: 16, CoalitionID: 1})
	p.AddParty(Party{Name: "Danmarksdemokraterne", Symbol: "Æ", Color: colornames.Royalblue, Seats: 10, CoalitionID: 1})
	p.AddParty(Party{Name: "Dansk Folkeparti", Symbol: "O", Color: colornames.Yellow, Seats: 16, CoalitionID: 1})
	p.AddParty(Party{Name: "Borgernes Parti", Symbol: "P", Color: colornames.Blueviolet, Seats: 4, CoalitionID: 1})

	borgerlige := Coalition{
		ID:    1,
		Order: 3,
		Name:  "Borgerlige",
		Color: colornames.Blue,
	}

	moderaterne := Coalition{
		ID:    2,
		Order: 2,
		Name:  "Moderaterne",
		Color: colornames.Purple,
	}

	rødgrønne := Coalition{
		ID:    3,
		Order: 1,
		Name:  "Rødgrønne",
		Color: colornames.Red,
	}

	p.AddCoalition(borgerlige)
	p.AddCoalition(rødgrønne)
	p.AddCoalition(moderaterne)

	d := NewSemicircleDiagram(p, SemicircleOptions{Rows: 7, InnerRadius: 80, AngleDegrees: 180, RowSpacing: 20, SeatRadius: 6, DiagramOptions: DiagramOptions{Width: 500, Renderer: NewSVGRenderer(), ShowCoalitions: true}})

	bc := NewBarChartDiagram(p, BarChartOptions{
		DiagramOptions: DiagramOptions{Width: 500, Renderer: NewSVGRenderer(), ShowCoalitions: true},
		Padding:        5,
		MaxHeight:      300,
		LabelHeight:    10,
		BarWidthRatio:  0.65,
	})
	rc := NewRectangularSeatingDiagram(p, RectangularSeatingOptions{
		DiagramOptions: DiagramOptions{Width: 500, Renderer: NewSVGRenderer(), ShowCoalitions: true},
		Rows:           9,
		SeatRadius:     5,
		Spacing:        12,
	})

	cc := NewCoalitionSeatingDiagram(p, CoalitionSeatingOptions{
		DiagramOptions:          DiagramOptions{Width: 500, ShowCoalitions: false, Renderer: NewSVGRenderer()},
		SeatsPerRow:             8,
		SeatRadius:              5,
		Spacing:                 12,
		CoalitionGap:            10,
		HeaderHeight:            20,
		HideCoalitionBackground: true,
	})

	for _, diagram := range []struct {
		name    string
		diagram Diagram
	}{
		{name: "semicircle", diagram: d},
		{name: "bar", diagram: bc},
		{name: "rectangular", diagram: rc},
		{name: "coalition", diagram: cc},
	} {
		t.Run(diagram.name, func(t *testing.T) {
			reader, err := diagram.diagram.AsReader()
			if err != nil {
				t.Fatal(err)
			}
			output, err := io.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(string(output), "<svg ") {
				t.Fatalf("%s diagram did not render SVG output", diagram.name)
			}
		})
	}
}
