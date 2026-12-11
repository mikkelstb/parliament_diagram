package parliament

import (
	"bytes"
	"fmt"
	"html"
	"image/color"
	"io"
	"os"
	"strings"
)

type SVGRenderer struct {
	width   int
	height  int
	circles strings.Builder
}

func NewSVGRenderer() *SVGRenderer {
	return &SVGRenderer{}
}

func (r *SVGRenderer) SetSize(width, height int) {
	r.width = width
	r.height = height
	r.circles.Reset()
}

func (r *SVGRenderer) DrawCircle(x, y, radius float64, cl color.Color) {
	nrgba := color.NRGBAModel.Convert(cl).(color.NRGBA)
	fmt.Fprintf(&r.circles, `<circle cx="%g" cy="%g" r="%g" fill="#%02x%02x%02x"`, x, y, radius, nrgba.R, nrgba.G, nrgba.B)
	if nrgba.A < 255 {
		fmt.Fprintf(&r.circles, ` fill-opacity="%g"`, float64(nrgba.A)/255)
	}
	r.circles.WriteString("/>\n")
}

func (r *SVGRenderer) DrawRectangle(x, y, width, height float64, cl color.Color) {
	nrgba := color.NRGBAModel.Convert(cl).(color.NRGBA)
	fmt.Fprintf(&r.circles, `<rect x="%g" y="%g" width="%g" height="%g" fill="#%02x%02x%02x"`, x, y, width, height, nrgba.R, nrgba.G, nrgba.B)
	if nrgba.A < 255 {
		fmt.Fprintf(&r.circles, ` fill-opacity="%g"`, float64(nrgba.A)/255)
	}
	r.circles.WriteString("/>\n")
}

func (r *SVGRenderer) DrawText(x, y float64, text string, cl color.Color) {
	r.DrawTextSize(x, y, text, cl, 13)
}

func (r *SVGRenderer) DrawTextSize(x, y float64, text string, cl color.Color, size float64) {
	r.DrawTextWithFamily(x, y, text, cl, size, "sans-serif")
}

func (r *SVGRenderer) DrawTextWithFamily(x, y float64, text string, cl color.Color, size float64, family string) {
	nrgba := color.NRGBAModel.Convert(cl).(color.NRGBA)
	fmt.Fprintf(&r.circles, `<text x="%g" y="%g" fill="#%02x%02x%02x" font-family="%s" font-size="%g" text-anchor="middle">%s</text>`+"\n", x, y, nrgba.R, nrgba.G, nrgba.B, html.EscapeString(family), size, html.EscapeString(text))
}

func (r *SVGRenderer) DrawTextLeft(x, y float64, text string, cl color.Color) {
	nrgba := color.NRGBAModel.Convert(cl).(color.NRGBA)
	fmt.Fprintf(&r.circles, `<text x="%g" y="%g" fill="#%02x%02x%02x" font-family="sans-serif" font-size="13" text-anchor="start">%s</text>`+"\n", x, y, nrgba.R, nrgba.G, nrgba.B, html.EscapeString(text))
}

func (r *SVGRenderer) encode() []byte {
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", r.width, r.height, r.width, r.height)
	svg.WriteString(r.circles.String())
	svg.WriteString("</svg>\n")
	return []byte(svg.String())
}

func (r *SVGRenderer) Save(filename string) error {
	return os.WriteFile(filename, r.encode(), 0o644)
}

func (r *SVGRenderer) Reader() (io.Reader, error) {
	return bytes.NewReader(r.encode()), nil
}
