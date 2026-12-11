package parliament

import (
	"image/color"
	"io"
)

type Renderer interface {
	SetSize(width, height int)
	DrawCircle(x, y, radius float64, cl color.Color)
	Save(filename string) error
	Reader() (io.Reader, error)
}

// RectangleRenderer is an optional Renderer capability used by bar charts.
type RectangleRenderer interface {
	DrawRectangle(x, y, width, height float64, cl color.Color)
}

// TextRenderer is an optional Renderer capability used for chart labels.
type TextRenderer interface {
	DrawText(x, y float64, text string, cl color.Color)
}

// SizedTextRenderer is an optional Renderer capability for text with a custom font size.
type SizedTextRenderer interface {
	DrawTextSize(x, y float64, text string, cl color.Color, size float64)
}

// FontFamilyTextRenderer is an optional Renderer capability for text with a custom font family.
type FontFamilyTextRenderer interface {
	DrawTextWithFamily(x, y float64, text string, cl color.Color, size float64, family string)
}

// LeftTextRenderer is an optional Renderer capability for left-aligned text.
type LeftTextRenderer interface {
	DrawTextLeft(x, y float64, text string, cl color.Color)
}
