package parliament

import (
	"bytes"
	"image/color"
	"image/png"
	"io"
	"os"

	"github.com/fogleman/gg"
	"golang.org/x/image/font/basicfont"
)

type PNGRenderer struct {
	context *gg.Context
}

func NewPNGRenderer() *PNGRenderer {
	return &PNGRenderer{}
}

func (r *PNGRenderer) SetSize(width, height int) {
	r.context = gg.NewContext(width, height)
	r.context.SetFontFace(basicfont.Face7x13)
}

func (r *PNGRenderer) DrawCircle(x, y, radius float64, cl color.Color) {
	r.context.DrawCircle(x, y, radius)
	r.context.SetColor(cl)
	r.context.Fill()
}

func (r *PNGRenderer) DrawRectangle(x, y, width, height float64, cl color.Color) {
	r.context.DrawRectangle(x, y, width, height)
	r.context.SetColor(cl)
	r.context.Fill()
}

func (r *PNGRenderer) DrawText(x, y float64, text string, cl color.Color) {
	r.context.SetColor(cl)
	r.context.DrawStringAnchored(text, x, y, 0.5, 1)
}

func (r *PNGRenderer) DrawTextSize(x, y float64, text string, cl color.Color, size float64) {
	scale := size / 13
	r.context.Push()
	r.context.ScaleAbout(scale, scale, x, y)
	r.DrawText(x, y, text, cl)
	r.context.Pop()
}

func (r *PNGRenderer) DrawTextLeft(x, y float64, text string, cl color.Color) {
	r.context.SetColor(cl)
	r.context.DrawStringAnchored(text, x, y, 0, 1)
}

func (r *PNGRenderer) encode() ([]byte, error) {
	var data bytes.Buffer
	if err := png.Encode(&data, r.context.Image()); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

func (r *PNGRenderer) Save(filename string) error {
	data, err := r.encode()
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0o644)
}

func (r *PNGRenderer) Reader() (io.Reader, error) {
	data, err := r.encode()
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(data), nil
}
