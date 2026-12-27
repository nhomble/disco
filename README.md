# disco

A music visualizer for your terminal.

## Install

```sh
brew install nhomble/tap/disco
```

On Windows, with [Scoop](https://scoop.sh):

```powershell
scoop bucket add nhomble https://github.com/nhomble/scoop-bucket
scoop install nhomble/disco
```

Or with Go:

```sh
go install github.com/nhomble/disco/cmd/disco@latest
```

## Usage

Play some music and pipe it in with [bpm](https://github.com/nhomble/bpm) and
[jq](https://jqlang.org):

```sh
bpm -f -json | jq --unbuffered -r '.bands | join(" ")' | disco
```

Press space for the next scene and q to quit.

Any other source works too. Each line it prints is one set of levels, from low to
high notes: numbers from 0 to 1, separated by spaces. Without music, try a wave:

```sh
awk 'BEGIN { for (t=0; ; t+=0.1) { for (i=0; i<24; i++) printf "%.2f ", 0.5+0.5*sin(t+i/3); print ""; fflush(); system("sleep 0.03") } }' | disco
```

Scenes can also be plugins. See [how to install or create one](docs/plugins.md).
