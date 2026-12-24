package diff

import (
	"reflect"
	"strings"
	"sync"
	"testing"

	"k8s.io/apimachinery/pkg/util/managedfields"

	"skiff/pkg/k8s"
)

var (
	tcOnce sync.Once
	tcVal  managedfields.TypeConverter
	tcErr  error
)

func testTC(t *testing.T) managedfields.TypeConverter {
	t.Helper()
	tcOnce.Do(func() { tcVal, tcErr = k8s.NewTypeConverter("") })
	if tcErr != nil {
		t.Fatalf("failed to build type converter: %v", tcErr)
	}
	return tcVal
}

type obj = map[string]interface{}
type list = []interface{}

func deployment(spec obj) obj {
	return obj{
		"apiVersion": "apps/v1",
		"kind":       "Deployment",
		"metadata":   obj{"name": "d", "namespace": "ns"},
		"spec":       spec,
	}
}

func container(name string, extra obj) obj {
	c := obj{"name": name, "image": name + ":1"}
	for k, v := range extra {
		c[k] = v
	}
	return c
}

func podSpec(containers ...interface{}) obj {
	return obj{"template": obj{"spec": obj{"containers": list(containers)}}}
}

func finalizers(names ...interface{}) obj {
	d := deployment(obj{})
	d["metadata"].(obj)["finalizers"] = list(names)
	return d
}

func TestGenerateTerraformStyle(t *testing.T) {
	const key = "apps/v1/Deployment/ns/d"
	const ckey = "example.com/v1/Widget/ns/w"
	widget := func(items list) obj {
		return obj{
			"apiVersion": "example.com/v1",
			"kind":       "Widget",
			"metadata":   obj{"name": "w", "namespace": "ns"},
			"spec":       obj{"items": items},
		}
	}

	tests := []struct {
		name       string
		key        string
		before     obj
		after      obj
		want       map[string]FieldChange
		wantAbsent bool
		wantErr    bool
	}{
		{
			name:   "added empty slice is a leaf",
			key:    key,
			before: deployment(obj{"template": obj{"spec": obj{}}}),
			after:  deployment(obj{"template": obj{"spec": obj{"tolerations": list{}}}}),
			want: map[string]FieldChange{
				"spec.template.spec.tolerations": {To: list{}},
			},
		},
		{
			name:   "added empty map is a leaf",
			key:    key,
			before: deployment(obj{"template": obj{"spec": obj{"volumes": list{obj{"name": "v"}}}}}),
			after:  deployment(obj{"template": obj{"spec": obj{"volumes": list{obj{"name": "v", "emptyDir": obj{}}}}}}),
			want: map[string]FieldChange{
				`spec.template.spec.volumes[name="v"].emptyDir`: {To: obj{}},
			},
		},
		{
			name:   "removed map yields only the leaf",
			key:    key,
			before: deployment(obj{"template": obj{"metadata": obj{"labels": obj{"a": "b"}}}}),
			after:  deployment(obj{"template": obj{"metadata": obj{}}}),
			want: map[string]FieldChange{
				"spec.template.metadata.labels.a": {From: "b"},
			},
		},
		{
			name:   "sidecar inserted at head of containers",
			key:    key,
			before: deployment(podSpec(container("app", nil))),
			after:  deployment(podSpec(container("sidecar", nil), container("app", nil))),
			want: map[string]FieldChange{
				`spec.template.spec.containers[name="sidecar"].name`:  {To: "sidecar"},
				`spec.template.spec.containers[name="sidecar"].image`: {To: "sidecar:1"},
			},
		},
		{
			name: "container port added",
			key:  key,
			before: deployment(podSpec(container("app", obj{
				"ports": list{obj{"containerPort": int64(80)}},
			}))),
			after: deployment(podSpec(container("app", obj{
				"ports": list{obj{"containerPort": int64(80)}, obj{"containerPort": int64(81)}},
			}))),
			want: map[string]FieldChange{
				`spec.template.spec.containers[name="app"].ports[containerPort=81].containerPort`: {To: int64(81)},
			},
		},
		{
			name:       "pure reorder of containers is not a change",
			key:        key,
			before:     deployment(podSpec(container("a", nil), container("b", nil))),
			after:      deployment(podSpec(container("b", nil), container("a", nil))),
			wantAbsent: true,
		},
		{
			name:   "unknown field is tolerated",
			key:    key,
			before: deployment(obj{"replicas": int64(1)}),
			after:  deployment(obj{"replicas": int64(1), "futureField": "x"}),
			want: map[string]FieldChange{
				"spec.futureField": {To: "x"},
			},
		},
		{
			name:   "CRD list change reports whole atomic list",
			key:    ckey,
			before: widget(list{"a", "b"}),
			after:  widget(list{"a", "c"}),
			want: map[string]FieldChange{
				"spec.items": {From: list{"a", "b"}, To: list{"a", "c"}},
			},
		},
		{
			name:   "set item stops repeating",
			key:    key,
			before: finalizers("a", "a"),
			after:  finalizers("a"),
			want: map[string]FieldChange{
				`metadata.finalizers[="a"]`: {From: list{"a", "a"}, To: "a"},
			},
		},
		{
			name:   "schema-invalid object errors",
			key:    key,
			before: deployment(obj{"replicas": int64(1)}),
			after: obj{
				"apiVersion": "apps/v1",
				"kind":       "Deployment",
				"metadata":   obj{"name": "d", "namespace": "ns", "labels": obj{"a": obj{"b": "c"}}},
				"spec":       obj{"replicas": int64(1)},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := GenerateTerraformStyle(
				map[string]map[string]interface{}{tt.key: tt.before},
				map[string]map[string]interface{}{tt.key: tt.after},
				testTC(t),
			)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			rc, ok := res.ResourceChanges[tt.key]
			if tt.wantAbsent {
				if ok {
					t.Fatalf("expected resource to be absent, got %#v", rc)
				}
				return
			}
			if !ok {
				t.Fatal("expected resource change, not found")
			}
			if !reflect.DeepEqual(rc.Change.Changes, tt.want) {
				t.Errorf("changes mismatch\n got: %#v\nwant: %#v", rc.Change.Changes, tt.want)
			}
		})
	}
}

func TestNamespace(t *testing.T) {
	const omitted = "apiVersion: v1\nkind: ConfigMap\nmetadata: {name: c}\ndata: {k: a}\n"
	const explicit = "apiVersion: v1\nkind: ConfigMap\nmetadata: {name: c, namespace: default}\ndata: {k: b}\n"
	tests := []struct {
		name          string
		before, after string
		wantKey       string
	}{
		{"never set", omitted, "", "v1/ConfigMap//c"},
		{"set", "", explicit, "v1/ConfigMap/default/c"},
		{"omitted matches default", omitted, explicit, "v1/ConfigMap/default/c"},
		{"default matches omitted", explicit, omitted, "v1/ConfigMap/default/c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := GenerateTerraformStyle(parse(t, tt.before), parse(t, tt.after), testTC(t))
			if err != nil {
				t.Fatal(err)
			}
			change, ok := res.ResourceChanges[tt.wantKey]
			if !ok || len(res.ResourceChanges) != 1 {
				t.Fatalf("want only %s, got %v", tt.wantKey, res.ResourceChanges)
			}
			if want := strings.Split(tt.wantKey, "/")[2]; change.Namespace != want {
				t.Errorf("namespace = %q, want %q", change.Namespace, want)
			}
		})
	}
}
