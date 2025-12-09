package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/example/lnco/pkg/quadlet"
)

func main() {
	filePath := flag.String("f", "", "Path to YAML manifest")
	flag.Parse()

	var data []byte
	var err error

	if *filePath != "" {
		data, err = os.ReadFile(*filePath)
	} else {
		data, err = io.ReadAll(os.Stdin)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	unit, err := quadlet.GenerateUnit(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating unit: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(unit)
}
