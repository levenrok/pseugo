package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"

	"github.com/levenrok/pseugo/diag"
	"github.com/levenrok/pseugo/lexer"
)

const (
	NAME    = "PseuGo"
	APPNAME = "psgo"
	VERSION = 0.1
)

func main() {
	version := flag.Bool("version", false, "Display interpreter version information.")

	flag.Usage = func() {
		fmt.Println("Usage: ", filepath.Base(os.Args[0]), "[options] <file>")
		fmt.Println("Options:")
		flag.PrintDefaults()
	}

	flag.Parse()

	info, ok := debug.ReadBuildInfo()
	var date, revision string
	if ok {
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				revision = fmt.Sprintf("%.9s", setting.Value)
			case "vcs.time":
				date = fmt.Sprintf("%.10s", setting.Value)
			}
		}
	}

	if *version {
		fmt.Printf("%s (%s) %v [%s/%s]\n",
			APPNAME,
			NAME,
			VERSION,
			runtime.GOOS,
			runtime.GOARCH)
		fmt.Printf("Revision %s\n", revision)
		fmt.Printf("Compiled at %s (%s)\n", date, info.GoVersion)
		os.Exit(0)
	}

	fileName := flag.Arg(0)
	if !lexer.Verify(fileName) {
		os.Exit(1)
	}

	_, err := os.Stat(fileName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			diag.Print(diag.Diagnostic{
				Error:    diag.ErrNoExist,
				Filename: fileName,
			})
		}

		os.Exit(1)
	}
}
