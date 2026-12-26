// Package remote runs a scene in another process.
package remote

import (
	"bytes"
	"fmt"
	"image"
	"net/rpc"
	"os/exec"
	"strings"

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

const pluginName = "scene"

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
	process *plugin.Client
	calls   *rpc.Client
	stderr  *bytes.Buffer
	next    RenderArgs
	err     error
}

// Open starts the program and connects to it.
func Open(program string) (*Scene, error) {
	stderr := &bytes.Buffer{}
	process := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig: handshake,
		Plugins:         plugin.PluginSet{pluginName: &scenePlugin{}},
		Cmd:             exec.Command(program),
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
	return &Scene{name: program, process: process, calls: calls.(*rpc.Client), stderr: stderr}, nil
}

func (s *Scene) Update(levels []float64, seconds float64) {
	s.next.Levels, s.next.Seconds = levels, seconds
}

func (s *Scene) Draw(img *image.RGBA) {
	if s.err != nil {
		return
	}
	s.next.Width, s.next.Height = img.Rect.Dx(), img.Rect.Dy()
	var pixels []byte
	if err := s.calls.Call("Plugin.Render", s.next, &pixels); err != nil {
		s.process.Kill() // waits for the program, so that stderr is complete
		reason, _, _ := strings.Cut(s.stderr.String(), "\n")
		s.err = fmt.Errorf("%s stopped: %w: %s", s.name, err, reason)
		return
	}
	copy(img.Pix, pixels)
}

// Err reports why Draw stopped drawing, or nil.
func (s *Scene) Err() error { return s.err }

func (s *Scene) Close() { s.process.Kill() }
