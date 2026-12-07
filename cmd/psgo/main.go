package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

const VERSION = 0.1

func main() {
	version := flag.Bool("version", false, "Display interpreter version information.")

	flag.Usage = func() {
		fmt.Println("Usage: ", filepath.Base(os.Args[0]), "[options] <file>")
		fmt.Println("Options:")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *version {
		fmt.Println("psgo (PseuGo) ", VERSION)
	}
}
