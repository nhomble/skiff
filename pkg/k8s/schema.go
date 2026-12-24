package k8s

import (
	"bytes"
	"compress/gzip"
	_ "embed" // embedded OpenAPI schema
	"encoding/json"
	"fmt"
	"io"
	"os"

	"k8s.io/apimachinery/pkg/util/managedfields"
	"k8s.io/kube-openapi/pkg/validation/spec"
)

//go:embed openapi/swagger.json.gz
var embeddedSchema []byte

// NewTypeConverter builds a TypeConverter from an OpenAPI v2 schema.
// An empty schemaPath uses the embedded Kubernetes schema; otherwise the
// plain JSON file at schemaPath is used.
func NewTypeConverter(schemaPath string) (managedfields.TypeConverter, error) {
	var raw []byte
	if schemaPath == "" {
		zr, err := gzip.NewReader(bytes.NewReader(embeddedSchema))
		if err != nil {
			return nil, fmt.Errorf("failed to open embedded schema: %w", err)
		}
		raw, err = io.ReadAll(zr)
		if err != nil {
			return nil, fmt.Errorf("failed to read embedded schema: %w", err)
		}
	} else {
		var err error
		raw, err = os.ReadFile(schemaPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read schema %s: %w", schemaPath, err)
		}
	}

	var sw spec.Swagger
	if err := json.Unmarshal(raw, &sw); err != nil {
		return nil, fmt.Errorf("failed to parse schema: %w", err)
	}
	defs := make(map[string]*spec.Schema, len(sw.Definitions))
	for k, v := range sw.Definitions {
		v := v
		defs[k] = &v
	}
	return managedfields.NewTypeConverter(defs, true)
}
