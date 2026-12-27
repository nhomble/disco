// Package disco lets another program add a scene to disco. Name the program
// disco-NAME, put it on the PATH, and run disco -scene NAME.
package disco

import (
	"image"

	"github.com/nhomble/disco/internal/remote"
)

// A Scene turns levels from 0 to 1 into a moving picture. Update and Draw take
// turns. There may be no levels, and their number may change between calls. Draw
// always gets a black image of the size to fill.
type Scene interface {
	Update(levels []float64, seconds float64)
	Draw(img *image.RGBA)
}

// Serve hands the scene to the disco that started this program.
func Serve(s Scene) {
	remote.Serve(s)
}
