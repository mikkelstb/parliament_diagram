package parliament_test

import (
	"path/filepath"
	"testing"

	parliament "github.com/mikkelstb/parliament_diagram"
)

func TestDrawing(t *testing.T) {
	p := parliament.NewParliament(179)
	diagram := parliament.NewSemicircleDiagram(p, parliament.SemicircleOptions{
		Rows:        7,
		InnerRadius: 150,
		SeatRadius:  10,
	})
	if err := diagram.AsFile(filepath.Join(t.TempDir(), "parliament.png")); err != nil {
		t.Fatal(err)
	}
}
