# disco

Draw numbers as moving pictures in your terminal.

## Install

```sh
brew install nhomble/tap/disco
```

Or with Go:

```sh
go install github.com/nhomble/disco/cmd/disco@latest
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

Scenes can also be plugins. See [how to install or create one](docs/plugins.md).
