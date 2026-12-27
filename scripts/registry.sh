#!/bin/sh
# Lists every example plugin in ./registry, built for this machine.
set -eu
version=0.1.0
protocol=1
platform=$(go env GOOS)_$(go env GOARCH)
suffix=$(go env GOEXE)

for source in examples/visualizer-*; do
	program=$(basename "$source")
	name=${program#visualizer-}
	out=registry/$name/$version
	mkdir -p "$out/$platform"
	go build -trimpath -ldflags="-w -s" -o "$out/$platform/$program$suffix" "./$source"
	sum=$(shasum -a 256 "$out/$platform/$program$suffix" | cut -d ' ' -f 1)
	echo "{\"url\": \"$platform/$program$suffix\", \"sha256\": \"$sum\"}" > "$out/$platform.json"
	echo "{\"versions\": [{\"version\": \"$version\", \"protocol\": $protocol, \"platforms\": [\"$platform\"]}]}" > "registry/$name/versions.json"
done
