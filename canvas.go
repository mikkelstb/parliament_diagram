package parliament

import (
	"fmt"
	"image/color"
	"io"
)

type Canvas struct {
	Width    int
	Height   int
	originX  float64
	originY  float64
	scale    float64
	renderer Renderer
}

func NewCanvas(width, height int) *Canvas {
	return newCanvas(width, height, NewPNGRenderer())
}

func newCanvas(width, height int, renderer Renderer) *Canvas {
	renderer.SetSize(width, height)
	return &Canvas{
		Width:    width,
		Height:   height,
		originX:  float64(width) / 2,
		originY:  float64(height) / 2,
		scale:    1,
		renderer: renderer,
	}
}

func (c *Canvas) DrawCircle(x, y, r float64, cl color.Color) {
	c.renderer.DrawCircle(x*c.scale+c.originX, c.originY-y*c.scale, r*c.scale, cl)
}

func (c *Canvas) DrawRectangle(x, y, width, height float64, cl color.Color) error {
	renderer, ok := c.renderer.(RectangleRenderer)
	if !ok {
		return fmt.Errorf("renderer %T does not support rectangles", c.renderer)
	}
	renderer.DrawRectangle(
		x*c.scale+c.originX,
		c.originY-(y+height)*c.scale,
		width*c.scale,
		height*c.scale,
		cl,
	)
	return nil
}

func (c *Canvas) DrawText(x, y float64, text string, cl color.Color) error {
	renderer, ok := c.renderer.(TextRenderer)
	if !ok {
		return fmt.Errorf("renderer %T does not support text", c.renderer)
	}
	renderer.DrawText(x*c.scale+c.originX, c.originY-y*c.scale, text, cl)
	return nil
}

func (c *Canvas) DrawTextSize(x, y float64, text string, cl color.Color, size float64) error {
	renderer, ok := c.renderer.(SizedTextRenderer)
	if !ok {
		return fmt.Errorf("renderer %T does not support custom text sizes", c.renderer)
	}
	renderer.DrawTextSize(x*c.scale+c.originX, c.originY-y*c.scale, text, cl, size)
	return nil
}

func (c *Canvas) DrawTextWithFamily(x, y float64, text string, cl color.Color, size float64, family string) error {
	renderer, ok := c.renderer.(FontFamilyTextRenderer)
	if !ok {
		return fmt.Errorf("renderer %T does not support custom text font families", c.renderer)
	}
	renderer.DrawTextWithFamily(x*c.scale+c.originX, c.originY-y*c.scale, text, cl, size, family)
	return nil
}

func (c *Canvas) Save(filename string) error {
	return c.renderer.Save(filename)
}

func (c *Canvas) Reader() (io.Reader, error) {
	return c.renderer.Reader()
}
