package main

import (
	"flag"
	"fmt"
)

const VERSION = 0.1

func main() {
	version := flag.Bool("version", false, "Display interpreter version information.")

	flag.Parse()

	if *version {
		fmt.Println("psgo (PseuGo) ", VERSION)
	}
}
