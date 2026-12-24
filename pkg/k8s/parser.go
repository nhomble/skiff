package k8s

import (
	"encoding/json"
	"fmt"
	"io"

	utiljson "k8s.io/apimachinery/pkg/util/json"
	"k8s.io/apimachinery/pkg/util/yaml"
)

// ParseYAMLStream parses a multi-document YAML stream and returns a map of K8s objects
// keyed by their unique identifier (apiVersion/kind/namespace/name)
func ParseYAMLStream(reader io.Reader) (map[string]map[string]interface{}, error) {
	objects, _, err := ParseYAMLStreamDuplicates(reader)
	return objects, err
}

// ParseYAMLStreamDuplicates is ParseYAMLStream that also returns the keys that
// appeared more than once. The last object with a key wins.
func ParseYAMLStreamDuplicates(reader io.Reader) (map[string]map[string]interface{}, []string, error) {
	objects := make(map[string]map[string]interface{})
	var duplicates []string
	decoder := yaml.NewYAMLOrJSONDecoder(reader, 4096)

	for {
		var raw json.RawMessage
		err := decoder.Decode(&raw)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("failed to decode YAML document: %w", err)
		}

		if len(raw) == 0 {
			continue
		}

		// utiljson keeps integers as int64, the unstructured convention.
		var obj map[string]interface{}
		if err := utiljson.Unmarshal(raw, &obj); err != nil {
			return nil, nil, fmt.Errorf("failed to decode YAML document: %w", err)
		}

		items, err := expandList(obj)
		if err != nil {
			return nil, nil, err
		}
		for _, item := range items {
			if len(item) == 0 {
				continue
			}
			key, err := GenerateObjectKey(item)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to generate object key: %w", err)
			}
			if _, seen := objects[key]; seen {
				duplicates = append(duplicates, key)
			}
			objects[key] = item
		}
	}

	return objects, duplicates, nil
}

// expandList returns the items of a v1 List (kubectl get -o yaml), including
// nested lists. Any other object is returned as is.
func expandList(obj map[string]interface{}) ([]map[string]interface{}, error) {
	if obj["apiVersion"] != "v1" || obj["kind"] != "List" {
		return []map[string]interface{}{obj}, nil
	}
	raw, ok := obj["items"].([]interface{})
	if !ok && obj["items"] != nil {
		return nil, fmt.Errorf("invalid List: items is not a list")
	}
	var objects []map[string]interface{}
	for i, el := range raw {
		item, ok := el.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid List: items[%d] is not an object", i)
		}
		expanded, err := expandList(item)
		if err != nil {
			return nil, err
		}
		objects = append(objects, expanded...)
	}
	return objects, nil
}

// GenerateObjectKey creates a unique identifier for a K8s object
// Format: apiVersion/kind/namespace/name (uses "default" when namespace not specified)
func GenerateObjectKey(obj map[string]interface{}) (string, error) {
	apiVersion, ok := obj["apiVersion"].(string)
	if !ok || apiVersion == "" {
		return "", fmt.Errorf("missing or invalid apiVersion")
	}

	kind, ok := obj["kind"].(string)
	if !ok || kind == "" {
		return "", fmt.Errorf("missing or invalid kind")
	}

	metadata, ok := obj["metadata"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("missing metadata")
	}

	name, ok := metadata["name"].(string)
	if !ok || name == "" {
		return "", fmt.Errorf("missing or invalid metadata.name")
	}

	namespace := "default"
	if ns, ok := metadata["namespace"].(string); ok && ns != "" {
		namespace = ns
	}

	return fmt.Sprintf("%s/%s/%s/%s", apiVersion, kind, namespace, name), nil
}
