// Command buriyani runs Buriyani programs from the terminal.
//
//	buriyani run hello.bry
//	buriyani hello.bry
//	buriyani run --max-steps 1000000 loop.bry
//	buriyani version
//
// ahanna() reads its answers from standard input, so programs can be used
// interactively or with piped input: printf 'Bdy\n24\n' | buriyani run ask.bry
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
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
	fmt.Fprintln(os.Stderr, "\nUsage:\n  buriyani run [--max-steps N] <file.bry>\n  buriyani version")
	fmt.Fprintln(os.Stderr, "\nahanna() reads answers from standard input. --max-steps stops runaway loops\nwith a PotOverflowError after N steps (default: no limit).")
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
	maxSteps := 0
	if len(args) > 0 && strings.HasPrefix(args[0], "--max-steps") {
		v, rest, ok := strings.Cut(args[0], "=")
		args = args[1:]
		if v != "--max-steps" {
			usage()
			os.Exit(2)
		}
		if !ok {
			if len(args) == 0 {
				usage()
				os.Exit(2)
			}
			rest, args = args[0], args[1:]
		}
		n, err := strconv.Atoi(rest)
		if err != nil || n < 0 {
			fmt.Fprintln(os.Stderr, "--max-steps ekata ganan ekak ona (0 = limit ekak naha).")
			os.Exit(2)
		}
		maxSteps = n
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
	opts := lang.Options{In: bufio.NewReader(os.Stdin), Out: os.Stdout, MaxSteps: maxSteps}
	if err := lang.RunWith(string(src), opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
