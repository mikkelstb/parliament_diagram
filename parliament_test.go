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

func TestAllocatePartySeatsUsesSainteLague(t *testing.T) {
	p := NewParliament(0)
	p.Parties = []Party{
		{Name: "A", Seats: 1000},
		{Name: "B", Seats: 600},
		{Name: "C", Seats: 300},
	}

	got := p.allocatePartySeats(7)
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

	got := p.allocatePartySeats(10)
	want := []int{3, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("allocatePartySeats(10) = %v, want %v", got, want)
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

	p.AddParty(Party{Name: "Vänsterpartiet", Symbol: "V", Abbrev: "V", Color: colornames.Darkred, Seats: 30})
	p.AddParty(Party{Name: "Miljöpartiet", Symbol: "MP", Abbrev: "MP", Color: colornames.Lightgreen, Seats: 22})
	p.AddParty(Party{Name: "Socialdemokraterna", Symbol: "S", Abbrev: "S", Color: colornames.Red, Seats: 99})
	p.AddParty(Party{Name: "Centerpartiet", Symbol: "C", Abbrev: "C", Color: colornames.Darkolivegreen, Seats: 25})
	p.AddParty(Party{Name: "Libdem", Symbol: "C", Abbrev: "C", Color: colornames.Lightblue, Seats: 22})
	p.AddParty(Party{Name: "Moderaterna", Symbol: "M", Abbrev: "M", Color: colornames.Blue, Seats: 70})
	p.AddParty(Party{Name: "Kristdemokraterna", Symbol: "M", Abbrev: "M", Color: colornames.Navy, Seats: 22})
	p.AddParty(Party{Name: "Sverigedemokraterna", Symbol: "SD", Abbrev: "SD", Color: colornames.Yellow, Seats: 62})
	d := NewRectangularSeatingDiagram(p, RectangularSeatingOptions{Rows: 10, SeatRadius: 10})

	filename := filepath.Join(t.TempDir(), "parliament.png")
	if err := d.AsFile(filename); err != nil {
		t.Fatal(err)
	}

	d.AsFile("riksdagen3.png")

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
	p.AddParty(Party{Name: "Alpha Party", Abbrev: "ALP", Seats: 6, Color: colornames.Red})
	p.AddParty(Party{Name: "Beta Party", Symbol: "B", Seats: 4, Color: colornames.Blue})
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
