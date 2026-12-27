// Command disco is a music visualizer for the terminal.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"golang.org/x/term"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("disco: ")

	name := flag.String("scene", sceneNames[0], strings.Join(sceneNames, ", ")+", or NAME to run disco-NAME from the PATH")
	fps := flag.Int("fps", 30, "frames drawn per second")
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(),
			"usage: producer | disco [-scene name] [-fps n]\n",
			"       disco install plugin\n\n",
			"A music visualizer for the terminal. Each line of input is one set of levels:\n",
			"numbers from 0 to 1, separated by spaces.\n",
			"Press space for the next scene and q to quit.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	var err error
	switch {
	case flag.Arg(0) == "install":
		if flag.NArg() != 2 {
			usageError("install needs the name of one plugin")
		}
		err = install(flag.Arg(1))
	case flag.NArg() > 0:
		usageError("unexpected argument %q", flag.Arg(0))
	case *fps < 1 || *fps > 120:
		usageError("-fps must be between 1 and 120")
	case term.IsTerminal(int(os.Stdin.Fd())):
		usageError("nothing is piped in")
	default:
		err = run(*name, *fps)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func usageError(format string, args ...any) {
	log.Printf(format, args...)
	flag.Usage()
	os.Exit(2)
}
