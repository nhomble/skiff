package diff

import (
	"errors"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/managedfields"
	"sigs.k8s.io/structured-merge-diff/v7/fieldpath"
	"sigs.k8s.io/structured-merge-diff/v7/typed"
	"sigs.k8s.io/structured-merge-diff/v7/value"
)

// TerraformStyleResult represents a flat diff format for easier policy writing
type TerraformStyleResult struct {
	ResourceChanges map[string]ResourceChange `json:"resource_changes"`
}

// ResourceChange represents a single resource change in Terraform style
type ResourceChange struct {
	Type       string `json:"type"`
	APIVersion string `json:"apiVersion"`
	Namespace  string `json:"namespace"`
	Name       string `json:"name"`
	Change     Change `json:"change"`
}

// FieldChange represents a change to a specific field
type FieldChange struct {
	From interface{} `json:"from"`
	To   interface{} `json:"to"`
}

// Change represents the before/after state and actions
type Change struct {
	Actions []string               `json:"actions"`
	Before  map[string]interface{} `json:"before,omitempty"`
	After   map[string]interface{} `json:"after,omitempty"`
	Changes map[string]FieldChange `json:"changes,omitempty"`
}

// GenerateTerraformStyle creates a flat diff format for easier policy writing
func GenerateTerraformStyle(before, after map[string]map[string]interface{}, tc managedfields.TypeConverter) (*TerraformStyleResult, error) {
	result := &TerraformStyleResult{
		ResourceChanges: make(map[string]ResourceChange),
	}

	// Parse all resource keys to extract metadata
	allKeys := make(map[string]bool)
	for key := range before {
		allKeys[key] = true
	}
	for key := range after {
		allKeys[key] = true
	}

	// Process each resource
	for key := range allKeys {
		beforeObj, beforeExists := before[key]
		afterObj, afterExists := after[key]

		apiVersion, kind, _, name := parseResourceKey(key)
		namespace := namespaceOf(beforeObj, afterObj)

		var change Change
		var actions []string

		if !beforeExists && afterExists {
			// Resource was created
			actions = []string{"create"}
			change = Change{
				Actions: actions,
				After:   afterObj,
			}
		} else if beforeExists && !afterExists {
			// Resource was deleted
			actions = []string{"delete"}
			change = Change{
				Actions: actions,
				Before:  beforeObj,
			}
		} else if beforeExists && afterExists {
			// Resource might be updated
			fieldChanges, changed, err := compareObjects(tc, beforeObj, afterObj)
			if err != nil {
				return nil, fmt.Errorf("failed to diff %s: %w", key, err)
			}
			if !changed {
				continue
			}
			actions = []string{"update"}
			change = Change{
				Actions: actions,
				Before:  beforeObj,
				After:   afterObj,
				Changes: fieldChanges,
			}
		}

		outputKey := strings.Join([]string{apiVersion, kind, namespace, name}, "/")
		result.ResourceChanges[outputKey] = ResourceChange{
			Type:       kind,
			APIVersion: apiVersion,
			Namespace:  namespace,
			Name:       name,
			Change:     change,
		}
	}

	return result, nil
}

// namespaceOf returns the namespace set by either manifest, or "" when neither
// sets one: the object is then cluster-scoped, or takes the namespace it is
// applied to. Resource keys say "default" there, so that an omitted namespace
// matches an explicit "default".
func namespaceOf(before, after map[string]interface{}) string {
	for _, obj := range []map[string]interface{}{after, before} {
		metadata, _ := obj["metadata"].(map[string]interface{})
		if namespace, _ := metadata["namespace"].(string); namespace != "" {
			return namespace
		}
	}
	return ""
}

// parseResourceKey extracts metadata from resource key format: apiVersion/kind/namespace/name
// Note: apiVersion may contain slashes (e.g., "autoscaling/v2")
func parseResourceKey(key string) (apiVersion, kind, namespace, name string) {
	parts := strings.Split(key, "/")
	if len(parts) >= 4 {
		// Handle cases where apiVersion contains slashes
		if len(parts) == 4 {
			// Simple case: v1/Kind/namespace/name
			apiVersion = parts[0]
			kind = parts[1]
			namespace = parts[2]
			name = parts[3]
		} else if len(parts) == 5 {
			// Complex case: group/version/Kind/namespace/name
			apiVersion = parts[0] + "/" + parts[1]
			kind = parts[2]
			namespace = parts[3]
			name = parts[4]
		}
	}
	return
}

// compareObjects diffs two objects using the schema-aware structured-merge-diff
// comparison. It reports whether anything changed and the per-path changes.
func compareObjects(tc managedfields.TypeConverter, beforeObj, afterObj map[string]interface{}) (map[string]FieldChange, bool, error) {
	b, a, err := toTyped(tc, beforeObj, afterObj)
	if err != nil {
		return nil, false, redactError(err, beforeObj)
	}
	fields, err := compareTyped(b, a, beforeObj, afterObj)
	if err != nil {
		return nil, false, redactError(err, beforeObj)
	}
	if len(fields) == 0 {
		return nil, false, nil
	}
	changes := make(map[string]FieldChange, len(fields))
	for _, f := range fields {
		changes[f.Key()] = FieldChange{From: f.From, To: f.To}
	}
	return changes, true, nil
}

// IsSecret reports whether obj is a core v1 Secret.
func IsSecret(obj map[string]interface{}) bool {
	return obj["apiVersion"] == "v1" && obj["kind"] == "Secret"
}

// redactError hides schema errors for Secrets, because they quote the
// offending value.
func redactError(err error, obj map[string]interface{}) error {
	if IsSecret(obj) {
		return errors.New("object does not match the schema (details hidden: they can contain Secret values)")
	}
	return err
}

// toTyped converts both objects with the schema, or with deduced types when
// the schema does not know the kind. List items may repeat a key, because
// Kubernetes accepts that, e.g. two env entries with the same name.
func toTyped(tc managedfields.TypeConverter, beforeObj, afterObj map[string]interface{}) (*typed.TypedValue, *typed.TypedValue, error) {
	b, err := tc.ObjectToTyped(&unstructured.Unstructured{Object: beforeObj}, typed.AllowDuplicates)
	var a *typed.TypedValue
	if err == nil {
		a, err = tc.ObjectToTyped(&unstructured.Unstructured{Object: afterObj}, typed.AllowDuplicates)
	}
	if err != nil {
		if !strings.Contains(err.Error(), "no corresponding type") {
			return nil, nil, err
		}
		// Unknown kind (e.g. CRD): diff with deduced types, lists are atomic.
		b, err = typed.DeducedParseableType.FromUnstructured(beforeObj)
		if err != nil {
			return nil, nil, err
		}
		a, err = typed.DeducedParseableType.FromUnstructured(afterObj)
		if err != nil {
			return nil, nil, err
		}
	}
	return b, a, nil
}

// compareTyped returns the changed leaf fields between two typed objects.
func compareTyped(b, a *typed.TypedValue, beforeObj, afterObj map[string]interface{}) ([]Field, error) {
	cmpResult, err := b.Compare(a)
	if err != nil {
		return nil, err
	}

	added, removed := cmpResult.Added.Leaves(), cmpResult.Removed.Leaves()
	// A set item that starts or stops repeating is both added and removed.
	both := added.Intersection(removed)

	var fields []Field
	added.Difference(both).Iterate(func(p fieldpath.Path) {
		fields = append(fields, Field{Path: p.Copy(), Op: OpAdd, To: valueAt(afterObj, p)})
	})
	removed.Difference(both).Iterate(func(p fieldpath.Path) {
		fields = append(fields, Field{Path: p.Copy(), Op: OpRemove, From: valueAt(beforeObj, p)})
	})
	cmpResult.Modified.Leaves().Union(both).Iterate(func(p fieldpath.Path) {
		fields = append(fields, Field{Path: p.Copy(), Op: OpChange, From: valueAt(beforeObj, p), To: valueAt(afterObj, p)})
	})
	return fields, nil
}

func pathKey(p fieldpath.Path) string {
	return strings.TrimPrefix(p.String(), ".")
}

// valueAt walks an unstructured object along a field path, returning nil if
// absent. If the path ends at a repeated list item, it returns all of them.
func valueAt(obj interface{}, p fieldpath.Path) interface{} {
	cur := obj
	for i, pe := range p {
		var ok bool
		last := i == len(p)-1
		switch {
		case pe.FieldName != nil:
			var m map[string]interface{}
			if m, ok = cur.(map[string]interface{}); ok {
				cur, ok = m[*pe.FieldName]
			}
		case pe.Key != nil: // associative list: element whose key fields match
			cur, ok = find(cur, last, func(el interface{}) bool {
				m, isMap := el.(map[string]interface{})
				if !isMap {
					return false
				}
				for _, f := range *pe.Key {
					if !value.Equals(value.NewValueInterface(m[f.Name]), f.Value) {
						return false
					}
				}
				return true
			})
		case pe.Value != nil: // set list: the element itself
			cur, ok = find(cur, last, func(el interface{}) bool {
				return value.Equals(value.NewValueInterface(el), *pe.Value)
			})
		case pe.Index != nil: // not emitted for schema'd or deduced lists; kept as a guard
			list, isList := cur.([]interface{})
			if ok = isList && *pe.Index >= 0 && *pe.Index < len(list); ok {
				cur = list[*pe.Index]
			}
		}
		if !ok {
			return nil
		}
	}
	return cur
}

// find returns the first element of list that satisfies match. With all set,
// it returns a list of them when there is more than one.
func find(list interface{}, all bool, match func(interface{}) bool) (interface{}, bool) {
	items, _ := list.([]interface{})
	var found []interface{}
	for _, el := range items {
		if match(el) {
			found = append(found, el)
		}
	}
	switch {
	case len(found) == 0:
		return nil, false
	case len(found) > 1 && all:
		return found, true
	}
	return found[0], true
}
