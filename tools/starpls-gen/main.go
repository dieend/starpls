package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	input := flag.String("input", "", "Input JSON file (default: stdin)")
	output := flag.String("output", "", "Output .pb file (default: stdout)")
	modules := flag.String("modules", "", "Comma-separated list of modules to include (default: all)")
	flag.Parse()

	var r io.Reader = os.Stdin
	if *input != "" {
		f, err := os.Open(*input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error opening input: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		r = f
	}

	data, err := io.ReadAll(r)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	var docs []StarModuleDoc
	if err := json.Unmarshal(data, &docs); err != nil {
		fmt.Fprintf(os.Stderr, "error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	var filter map[string]bool
	if *modules != "" {
		filter = make(map[string]bool)
		for _, m := range strings.Split(*modules, ",") {
			filter[strings.TrimSpace(m)] = true
		}
	}

	builtins := Convert(docs, filter)
	pb := builtins.Marshal()

	if *output != "" {
		if err := os.WriteFile(*output, pb, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "error writing output: %v\n", err)
			os.Exit(1)
		}
	} else {
		os.Stdout.Write(pb)
	}
}
