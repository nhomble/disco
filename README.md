# disco

Draw numbers as moving pictures in your terminal.

## Install

```sh
make install
```

## Usage

Pipe in one line per frame: numbers from 0 to 1, separated by spaces.

```sh
producer | disco
```

Press space for the next scene and q to quit.

No producer at hand? Try a wave:

```sh
awk 'BEGIN { for (t=0; ; t+=0.1) { for (i=0; i<24; i++) printf "%.2f ", 0.5+0.5*sin(t+i/3); print ""; fflush(); system("sleep 0.03") } }' | disco
```

Or your music, with [bpm](https://github.com/nhomble/bpm):

```sh
bpm -f -json | jq --unbuffered -r '.bands | join(" ")' | disco
```

## Plugins

```sh
make registry
python3 -m http.server -d registry 8000
```

Then, in another terminal:

```sh
export DISCO_REGISTRY=http://localhost:8000
disco install fire
producer | disco -scene fire
```

## Your own scenes

A scene can be a separate program, named `disco-NAME` and on your `PATH`:

```go
package main

import "github.com/nhomble/disco"

func main() { disco.Serve(&myScene{}) }
```

`myScene` needs the two methods of `disco.Scene`. Run it with
`disco -scene NAME`. See [fire](examples/disco-fire/main.go) for a
complete one.
