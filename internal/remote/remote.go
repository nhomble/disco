// Package remote runs a scene in another process.
package remote

import (
	"fmt"
	"image"
	"net/rpc"
	"os"
	"os/exec"
	"time"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
)

// ProtocolVersion must grow when a change would break existing plugins.
const ProtocolVersion = 1

// The cookie only makes a plugin explain itself when a person runs it directly.
var handshake = plugin.HandshakeConfig{
	ProtocolVersion:  ProtocolVersion,
	MagicCookieKey:   "VISUALIZER_PLUGIN",
	MagicCookieValue: "scene",
}

const (
	pluginName  = "scene"
	drawTimeout = 2 * time.Second
)

type scene interface {
	Update(levels []float64, seconds float64)
	Draw(img *image.RGBA)
}

// RenderArgs carries an Update and a Draw, to cross between processes only once
// per frame.
type RenderArgs struct {
	Levels        []float64
	Seconds       float64
	Width, Height int
}

func Serve(s scene) {
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: handshake,
		Plugins:         plugin.PluginSet{pluginName: &scenePlugin{s}},
		Logger:          hclog.NewNullLogger(),
	})
}

// Server is exported because net/rpc requires it.
type Server struct {
	scene scene
}

func (s *Server) Render(args RenderArgs, pixels *[]byte) error {
	s.scene.Update(args.Levels, args.Seconds)
	img := image.NewRGBA(image.Rect(0, 0, args.Width, args.Height))
	s.scene.Draw(img)
	*pixels = img.Pix
	return nil
}

type scenePlugin struct {
	scene scene
}

func (p *scenePlugin) Server(*plugin.MuxBroker) (any, error) {
	return &Server{p.scene}, nil
}

func (p *scenePlugin) Client(_ *plugin.MuxBroker, c *rpc.Client) (any, error) {
	return c, nil
}

// Scene is the visualizer's side of a scene in another process.
type Scene struct {
	name    string
	program *exec.Cmd
	process *plugin.Client
	calls   *rpc.Client
	stderr  *tail
	next    RenderArgs
	err     error
}

// Open starts the program and connects to it.
func Open(program string) (*Scene, error) {
	// go-plugin gives the program our stdin, where it could swallow the levels.
	nothing, err := os.Open(os.DevNull)
	if err != nil {
		return nil, err
	}
	defer nothing.Close()
	defer func(stdin *os.File) { os.Stdin = stdin }(os.Stdin)
	os.Stdin = nothing

	command, stderr := exec.Command(program), &tail{}
	process := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig: handshake,
		Plugins:         plugin.PluginSet{pluginName: &scenePlugin{}},
		Cmd:             command,
		Stderr:          stderr,
		Logger:          hclog.NewNullLogger(),
	})
	connection, err := process.Client()
	if err != nil {
		process.Kill()
		return nil, fmt.Errorf("%s: %w", program, err)
	}
	calls, err := connection.Dispense(pluginName)
	if err != nil {
		process.Kill()
		return nil, fmt.Errorf("%s: %w", program, err)
	}
	return &Scene{name: program, program: command, process: process, calls: calls.(*rpc.Client), stderr: stderr}, nil
}

func (s *Scene) Update(levels []float64, seconds float64) {
	s.next.Levels, s.next.Seconds = levels, seconds
}

func (s *Scene) Draw(img *image.RGBA) {
	if s.err != nil {
		return
	}
	s.next.Width, s.next.Height = img.Rect.Dx(), img.Rect.Dy()
	pixels, err := s.render()
	if err == nil && len(pixels) != len(img.Pix) {
		err = fmt.Errorf("sent %d bytes for a picture of %d", len(pixels), len(img.Pix))
	}
	if err != nil {
		s.process.Kill() // waits for the program, so that stderr is complete
		s.err = fmt.Errorf("%s stopped: %w %s", s.name, err, s.stderr.reason())
		return
	}
	copy(img.Pix, pixels)
}

func (s *Scene) render() ([]byte, error) {
	var pixels []byte
	call := s.calls.Go("Plugin.Render", s.next, &pixels, make(chan *rpc.Call, 1))
	select {
	case <-call.Done:
		return pixels, call.Error
	case <-time.After(drawTimeout):
		s.program.Process.Kill() // a stuck program would ignore the polite request
		return nil, fmt.Errorf("no picture after %v", drawTimeout)
	}
}

// Err reports why Draw stopped drawing, or nil.
func (s *Scene) Err() error { return s.err }

func (s *Scene) Close() { s.process.Kill() }
