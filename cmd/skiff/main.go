package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"skiff/pkg/diff"
	"skiff/pkg/k8s"
	"skiff/pkg/report"
)

func main() {
	schemaPath := flag.String("schema", "", "OpenAPI v2 schema JSON `FILE`, e.g. from kubectl get --raw /openapi/v2 (default: embedded Kubernetes v1.38.0)")
	output := flag.String("o", "json", "output `FORMAT`: json, or html for a self-contained report")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [-o json|html] [--schema FILE] <before> <after>\n\n<before> and <after> are manifest files, or directories of them,\ne.g. before.yaml after.yaml\n\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(1)
	}
	if *output != "json" && *output != "html" {
		fmt.Fprintf(os.Stderr, "Error: unknown output format %q (want json or html)\n", *output)
		os.Exit(1)
	}

	beforePath := flag.Arg(0)
	afterPath := flag.Arg(1)

	tc, err := k8s.NewTypeConverter(*schemaPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading schema: %v\n", err)
		os.Exit(1)
	}

	beforeObjects, beforeWarnings, err := k8s.Load(beforePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	afterObjects, afterWarnings, err := k8s.Load(afterPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if *output == "html" {
		if err := report.Write(os.Stdout, report.Input{
			BeforeName: beforePath,
			AfterName:  afterPath,
			Resources:  diff.Plan(beforeObjects, afterObjects, tc),
			Warnings:   append(beforeWarnings, afterWarnings...),
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing report: %v\n", err)
			os.Exit(1)
		}
		return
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
