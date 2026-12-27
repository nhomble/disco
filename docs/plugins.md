# Plugins

A plugin is a separate program that draws one scene. The program for the scene
`fire` is called `disco-fire`.

## Install a plugin

Plugins come from a [registry](https://github.com/nhomble/disco-registry). Tell
disco where it is, then install by name:

```sh
export DISCO_REGISTRY=http://localhost:8000
disco install fire
producer | disco -scene fire
```

This picks the newest version for your machine, checks its checksum and puts
`disco-fire` next to `disco`. Install again to upgrade, or delete the file to
uninstall.

A plugin does not have to come from a registry: disco also runs any
`disco-NAME` on your `PATH`.

Plugins run with your permissions, like any other program, so only install ones
you trust.

## Create a plugin

This one draws a disc that grows with the levels.

Start a project named after the scene:

```sh
mkdir disco-pulse && cd disco-pulse
go mod init example.com/disco-pulse
```

Write the scene in `main.go`:

```go
package main

import (
	"image"
	"image/color"
	"math"

	"github.com/nhomble/disco"
)

type pulse struct {
	size float64
}

func (p *pulse) Update(levels []float64, seconds float64) {
	p.size = max(0, p.size-seconds)
	for _, level := range levels {
		p.size = max(p.size, level)
	}
}

func (p *pulse) Draw(img *image.RGBA) {
	width, height := img.Rect.Dx(), img.Rect.Dy()
	radius := p.size * float64(min(width, height)) / 2
	for y := range height {
		for x := range width {
			if math.Hypot(float64(x-width/2), float64(y-height/2)) < radius {
				img.SetRGBA(x, y, color.RGBA{255, 0, 128, 255})
			}
		}
	}
}

func main() { disco.Serve(&pulse{}) }
```

Build it and run it from the current folder:

```sh
go mod tidy
go build && producer | PATH="$PWD:$PATH" disco -scene pulse
```

### Good to know

- `Update` gets the newest levels, from 0 to 1, and the seconds since the last
  update. Multiply movement by the seconds to keep its speed the same at any
  `-fps`.
- There may be no levels, and their number may change, so do not count on
  `levels[0]`.
- The window can be resized at any time. Take the size from `img` on every
  `Draw`, and remember positions as shares of the picture instead of pixels.
- disco stops a plugin that takes more than 2 seconds to draw.
- If a plugin panics, disco quits and shows the reason.

[disco-fire](https://github.com/nhomble/disco-fire) is a complete example with
tests.

### Share it

Build it for the platforms you support, publish the programs, and add them to
the [registry](https://github.com/nhomble/disco-registry).
