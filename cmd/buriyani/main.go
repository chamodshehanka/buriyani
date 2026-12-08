// Command buriyani runs Buriyani programs from the terminal.
//
//	buriyani run hello.bry
//	buriyani hello.bry
//	buriyani version
package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/chamodshehanka/buriyani/lang"
)

// version is set at release time with -ldflags "-X main.version=v1.2.3".
// For go install ...@v1.2.3 it falls back to the module version.
var version = "dev"

func init() {
	if version != "dev" {
		return
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		version = bi.Main.Version
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Buriyani "+version+": a high-level language, slow cooked in Go.")
	fmt.Fprintln(os.Stderr, "\nUsage:\n  buriyani run <file.bry>\n  buriyani version")
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	switch args[0] {
	case "version", "--version", "-v":
		fmt.Println("buriyani", version)
		return
	case "help", "--help", "-h":
		usage()
		return
	case "run":
		args = args[1:]
	}
	if len(args) != 1 {
		usage()
		os.Exit(2)
	}
	src, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Recipe file eka hoyaganna ba:", err)
		os.Exit(1)
	}
	if err := lang.Run(string(src), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
