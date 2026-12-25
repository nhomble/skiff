package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"

	"skiff/pkg/diff"
	"skiff/pkg/k8s"
	"skiff/pkg/report"
)

// schemaVersion is the Kubernetes version of the embedded schema. Keep it in
// step with K8S_VERSION in the Makefile.
const schemaVersion = "v1.38.0"

// version describes this build. Go records the version from the git tag or
// commit; it is "(devel)" when built without git metadata.
func version() string {
	v := "(devel)"
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		v = info.Main.Version
	}
	return fmt.Sprintf("skiff %s (Kubernetes schema %s, %s, %s/%s)", v, schemaVersion, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

func main() {
	schemaPath := flag.String("schema", "", "OpenAPI v2 schema JSON `FILE`, e.g. from kubectl get --raw /openapi/v2 (default: embedded Kubernetes "+schemaVersion+")")
	output := flag.String("o", "json", "output `FORMAT`: json, or html for a self-contained report")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [-o json|html] [--schema FILE] <before> <after>\n\n<before> and <after> are manifest files, or directories of them,\ne.g. before.yaml after.yaml\n\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println(version())
		return
	}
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

	for _, warning := range append(beforeWarnings, afterWarnings...) {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", warning)
	}

	result, err := diff.Compare(beforeObjects, afterObjects, tc)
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
