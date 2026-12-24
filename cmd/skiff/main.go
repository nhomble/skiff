package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"skiff/pkg/diff"
	"skiff/pkg/k8s"
)

func main() {
	schemaPath := flag.String("schema", "", "OpenAPI v2 schema JSON `FILE`, e.g. from kubectl get --raw /openapi/v2 (default: embedded Kubernetes v1.38.0)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [--schema FILE] <before.yaml> <after.yaml>\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(1)
	}

	beforePath := flag.Arg(0)
	afterPath := flag.Arg(1)

	tc, err := k8s.NewTypeConverter(*schemaPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading schema: %v\n", err)
		os.Exit(1)
	}

	beforeFile, err := os.Open(beforePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", beforePath, err)
		os.Exit(1)
	}
	defer beforeFile.Close() // nolint:errcheck

	afterFile, err := os.Open(afterPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", afterPath, err)
		os.Exit(1)
	}
	defer afterFile.Close() // nolint:errcheck

	beforeObjects, err := k8s.ParseYAMLStream(beforeFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing %s: %v\n", beforePath, err)
		os.Exit(1)
	}

	afterObjects, err := k8s.ParseYAMLStream(afterFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing %s: %v\n", afterPath, err)
		os.Exit(1)
	}

	result, err := diff.GenerateTerraformStyle(beforeObjects, afterObjects, tc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating diff: %v\n", err)
		os.Exit(1)
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding output: %v\n", err)
		os.Exit(1)
	}
}
