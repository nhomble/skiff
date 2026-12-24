package diff

import (
	"reflect"
	"sort"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/managedfields"
	"sigs.k8s.io/structured-merge-diff/v7/fieldpath"
	"sigs.k8s.io/structured-merge-diff/v7/schema"
	"sigs.k8s.io/structured-merge-diff/v7/typed"
	"sigs.k8s.io/structured-merge-diff/v7/value"
)

// Op is the kind of change made to a field.
type Op string

const (
	OpAdd     Op = "add"
	OpRemove  Op = "remove"
	OpChange  Op = "change"
	OpReorder Op = "reorder"
)

// Field is one changed field. For OpReorder, From and To hold the identities
// of the list elements in their old and new order.
type Field struct {
	Path fieldpath.Path
	Op   Op
	From interface{}
	To   interface{}
}

// Key returns the path as used in the JSON output.
func (f Field) Key() string { return pathKey(f.Path) }

// Resource is one changed resource in a Plan.
type Resource struct {
	Action     string // create, update or delete
	APIVersion string
	Kind       string
	Namespace  string // empty when the manifest does not set one
	Name       string
	Secret     bool
	Fields     []Field
	// Warning is set when the object did not match the schema and was
	// compared without it.
	Warning string
}

// Plan lists changed resources in a form meant for people. Unlike
// GenerateTerraformStyle it reports list reorders, lists the fields of created
// and deleted resources, treats an omitted port protocol as TCP, and falls back
// to a schema-less diff for objects the schema rejects.
func Plan(before, after map[string]map[string]interface{}, tc managedfields.TypeConverter) []Resource {
	keys := make([]string, 0, len(before)+len(after))
	for key := range before {
		keys = append(keys, key)
	}
	for key := range after {
		if _, ok := before[key]; !ok {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	var resources []Resource
	for _, key := range keys {
		b, inBefore := before[key]
		a, inAfter := after[key]
		action, obj := "update", a
		switch {
		case !inBefore:
			action = "create"
			b = map[string]interface{}{"apiVersion": a["apiVersion"], "kind": a["kind"]}
		case !inAfter:
			action, obj = "delete", b
			a = map[string]interface{}{"apiVersion": b["apiVersion"], "kind": b["kind"]}
		}

		fields, warning := planFields(tc, b, a)
		if action == "update" && len(fields) == 0 {
			continue
		}
		sort.SliceStable(fields, func(i, j int) bool { return fields[i].Path.Compare(fields[j].Path) < 0 })

		apiVersion, kind, _, name := parseResourceKey(key)
		metadata, _ := obj["metadata"].(map[string]interface{})
		namespace, _ := metadata["namespace"].(string)
		resources = append(resources, Resource{
			Action:     action,
			APIVersion: apiVersion,
			Kind:       kind,
			Namespace:  namespace,
			Name:       name,
			Secret:     IsSecret(obj),
			Fields:     fields,
			Warning:    warning,
		})
	}
	return resources
}

// planFields diffs two objects, falling back to a schema-less diff with a
// warning when either one does not match the schema.
func planFields(tc managedfields.TypeConverter, beforeObj, afterObj map[string]interface{}) ([]Field, string) {
	fields, err := schemaFields(tc, beforeObj, afterObj)
	if err == nil {
		return fields, ""
	}
	return plainFields(nil, beforeObj, afterObj),
		"Compared without the schema: " + redactError(err, beforeObj).Error()
}

func schemaFields(tc managedfields.TypeConverter, beforeObj, afterObj map[string]interface{}) ([]Field, error) {
	b, a, err := toTyped(tc, beforeObj, afterObj)
	if err != nil {
		return nil, err
	}

	// Default port protocols, which are part of a port's identity, so that
	// "port 80" and "port 80/TCP" match.
	beforeObj, afterObj = runtime.DeepCopyJSON(beforeObj), runtime.DeepCopyJSON(afterObj)
	defaultProtocol(b.Schema(), b.TypeRef(), beforeObj)
	defaultProtocol(a.Schema(), a.TypeRef(), afterObj)
	if b, a, err = toTyped(tc, beforeObj, afterObj); err != nil {
		return nil, err
	}

	fields, err := compareTyped(b, a, beforeObj, afterObj)
	if err != nil {
		return nil, err
	}
	return append(fields, reorders(b, a, beforeObj, afterObj)...), nil
}

// fieldType returns the type of a named field of m.
func fieldType(m *schema.Map, name string) schema.TypeRef {
	if f, ok := m.FindField(name); ok {
		return f.Type
	}
	return m.ElementType
}

// defaultProtocol sets protocol: TCP on elements of lists keyed by protocol
// (container and Service ports) that omit it.
func defaultProtocol(s *schema.Schema, tr schema.TypeRef, v interface{}) {
	atom, ok := s.Resolve(tr)
	if !ok {
		return
	}
	switch v := v.(type) {
	case map[string]interface{}:
		if atom.Map == nil {
			return
		}
		for name, child := range v {
			defaultProtocol(s, fieldType(atom.Map, name), child)
		}
	case []interface{}:
		if atom.List == nil {
			return
		}
		keyed := false
		for _, k := range atom.Keys {
			keyed = keyed || k == "protocol"
		}
		for _, el := range v {
			if m, ok := el.(map[string]interface{}); ok && keyed && m["protocol"] == nil {
				m["protocol"] = "TCP"
			}
			defaultProtocol(s, atom.List.ElementType, el)
		}
	}
}

// reorders finds associative lists whose common elements changed order, which
// the schema-aware comparison ignores.
func reorders(b, a *typed.TypedValue, beforeObj, afterObj map[string]interface{}) []Field {
	var fields []Field
	s := a.Schema()

	var walk func(tr schema.TypeRef, p fieldpath.Path, before, after interface{})
	walk = func(tr schema.TypeRef, p fieldpath.Path, before, after interface{}) {
		atom, ok := s.Resolve(tr)
		if !ok {
			return
		}
		if bm, am, ok := bothMaps(before, after); ok {
			if atom.Map == nil || atom.Map.ElementRelationship == schema.Atomic {
				return
			}
			for name, child := range am {
				if old, ok := bm[name]; ok {
					walk(fieldType(atom.Map, name), childPath(p, fieldpath.FieldNameElement(name)), old, child)
				}
			}
			return
		}
		bl, al, ok := bothLists(before, after)
		if !ok || atom.List == nil || atom.List.ElementRelationship != schema.Associative {
			return
		}
		if f, ok := reorder(p, bl, al, atom.Keys); ok {
			fields = append(fields, f)
		}
		old := make(map[string]interface{}, len(bl))
		for _, el := range bl {
			old[identity(el, atom.Keys).String()] = el
		}
		for _, el := range al {
			id := identity(el, atom.Keys)
			if o, ok := old[id.String()]; ok {
				walk(atom.List.ElementType, childPath(p, id), o, el)
			}
		}
	}
	walk(a.TypeRef(), nil, beforeObj, afterObj)
	return fields
}

// reorder compares the order of the elements present in both lists. A repeated
// element counts once, at its first position.
func reorder(p fieldpath.Path, before, after []interface{}, keys []string) (Field, bool) {
	order := func(l []interface{}) []string {
		ids := make([]string, len(l))
		for i, el := range l {
			ids[i] = identity(el, keys).String()
		}
		return ids
	}
	common := func(ids, other []string) []string {
		in := make(map[string]bool, len(other))
		for _, id := range other {
			in[id] = true
		}
		var out []string
		for _, id := range ids {
			if in[id] {
				out = append(out, id)
				delete(in, id)
			}
		}
		return out
	}
	from, to := order(before), order(after)
	if reflect.DeepEqual(common(from, to), common(to, from)) {
		return Field{}, false
	}
	return Field{Path: p, Op: OpReorder, From: from, To: to}, true
}

// identity returns the path element that names a list element.
func identity(el interface{}, keys []string) fieldpath.PathElement {
	m, ok := el.(map[string]interface{})
	if !ok || len(keys) == 0 {
		return fieldpath.ValueElement(value.NewValueInterface(el))
	}
	var fl value.FieldList
	for _, k := range keys {
		if v, ok := m[k]; ok {
			fl = append(fl, value.Field{Name: k, Value: value.NewValueInterface(v)})
		}
	}
	fl.Sort()
	return fieldpath.PathElement{Key: &fl}
}

// plainFields diffs two values without a schema. Lists of uniquely named
// objects are matched by name; any other list is compared as a whole.
func plainFields(p fieldpath.Path, before, after interface{}) []Field {
	if reflect.DeepEqual(before, after) {
		return nil
	}
	if bm, am, ok := bothMaps(before, after); ok {
		var fields []Field
		for name, old := range bm {
			child := childPath(p, fieldpath.FieldNameElement(name))
			if v, ok := am[name]; ok {
				fields = append(fields, plainFields(child, old, v)...)
			} else {
				fields = append(fields, leaves(child, OpRemove, old)...)
			}
		}
		for name, v := range am {
			if _, ok := bm[name]; !ok {
				fields = append(fields, leaves(childPath(p, fieldpath.FieldNameElement(name)), OpAdd, v)...)
			}
		}
		return fields
	}
	if bl, al, ok := bothLists(before, after); ok && uniquelyNamed(bl) && uniquelyNamed(al) {
		keys := []string{"name"}
		var fields []Field
		if f, ok := reorder(p, bl, al, keys); ok {
			fields = append(fields, f)
		}
		index := func(l []interface{}) map[string]interface{} {
			byID := make(map[string]interface{}, len(l))
			for _, el := range l {
				byID[identity(el, keys).String()] = el
			}
			return byID
		}
		old, cur := index(bl), index(al)
		for _, el := range bl {
			id := identity(el, keys)
			if v, ok := cur[id.String()]; ok {
				fields = append(fields, plainFields(childPath(p, id), el, v)...)
			} else {
				fields = append(fields, leaves(childPath(p, id), OpRemove, el)...)
			}
		}
		for _, el := range al {
			id := identity(el, keys)
			if _, ok := old[id.String()]; !ok {
				fields = append(fields, leaves(childPath(p, id), OpAdd, el)...)
			}
		}
		return fields
	}
	return []Field{{Path: p, Op: OpChange, From: before, To: after}}
}

// leaves lists the fields of an added or removed value. Maps are split into
// their fields so that masking and hiding by path apply at every depth.
func leaves(p fieldpath.Path, op Op, v interface{}) []Field {
	if m, ok := v.(map[string]interface{}); ok && len(m) > 0 {
		var fields []Field
		for name, child := range m {
			fields = append(fields, leaves(childPath(p, fieldpath.FieldNameElement(name)), op, child)...)
		}
		return fields
	}
	if op == OpRemove {
		return []Field{{Path: p, Op: op, From: v}}
	}
	return []Field{{Path: p, Op: op, To: v}}
}

func uniquelyNamed(l []interface{}) bool {
	seen := make(map[string]bool, len(l))
	for _, el := range l {
		m, _ := el.(map[string]interface{})
		name, _ := m["name"].(string)
		if name == "" || seen[name] {
			return false
		}
		seen[name] = true
	}
	return true
}

func bothMaps(before, after interface{}) (b, a map[string]interface{}, ok bool) {
	b, okB := before.(map[string]interface{})
	a, okA := after.(map[string]interface{})
	return b, a, okB && okA
}

func bothLists(before, after interface{}) (b, a []interface{}, ok bool) {
	b, okB := before.([]interface{})
	a, okA := after.([]interface{})
	return b, a, okB && okA
}

// childPath returns p + pe without sharing p's backing array.
func childPath(p fieldpath.Path, pe fieldpath.PathElement) fieldpath.Path {
	return append(p[:len(p):len(p)], pe)
}
