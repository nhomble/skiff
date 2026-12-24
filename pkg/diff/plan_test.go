package diff

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"skiff/pkg/k8s"
)

func parse(t *testing.T, text string) map[string]map[string]interface{} {
	t.Helper()
	objects, err := k8s.ParseYAMLStream(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return objects
}

var update = flag.Bool("update", false, "rewrite expected.json in test/golden")

// Each directory in test/golden holds before.yaml, after.yaml and the exact
// JSON output for them. A schema.json there replaces the embedded schema, as
// --schema does. The JSON output is an interface for policies, so a
// difference is a breaking change unless it is intended.
func TestGolden(t *testing.T) {
	cases, err := filepath.Glob("../../test/golden/*")
	if err != nil || len(cases) == 0 {
		t.Fatalf("no golden cases found: %v", err)
	}
	for _, dir := range cases {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			load := func(name string) map[string]map[string]interface{} {
				objects, _, err := k8s.Load(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				return objects
			}
			tc := testTC(t)
			schema := filepath.Join(dir, "schema.json")
			if _, err := os.Stat(schema); err == nil {
				if tc, err = k8s.NewTypeConverter(schema); err != nil {
					t.Fatal(err)
				}
			}
			res, err := GenerateTerraformStyle(load("before.yaml"), load("after.yaml"), tc)
			if err != nil {
				t.Fatal(err)
			}
			var got bytes.Buffer
			enc := json.NewEncoder(&got)
			enc.SetIndent("", "  ")
			if err := enc.Encode(res); err != nil {
				t.Fatal(err)
			}
			expected := filepath.Join(dir, "expected.json")
			if *update {
				if err := os.WriteFile(expected, got.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(expected)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Bytes(), want) {
				t.Errorf("JSON output changed\n got: %s\nwant: %s", got.String(), want)
			}
		})
	}
}

const podHead = `apiVersion: v1
kind: Pod
metadata: {name: p, namespace: ns}
spec:
`

func TestPlanUpdate(t *testing.T) {
	const app = `spec.containers[name="app"]`
	tests := []struct {
		name          string
		before, after string
		want          map[string]Op
		wantWarning   string
	}{
		{
			name:   "inserted items show alone",
			before: "  containers: [{name: app, image: a, env: [{name: A, value: '1'}], ports: [{containerPort: 80}], volumeMounts: [{name: v, mountPath: /a}]}]\n  volumes: [{name: v, emptyDir: {}}]\n",
			after:  "  containers: [{name: app, image: a, env: [{name: Z, value: '0'}, {name: A, value: '1'}], ports: [{containerPort: 53, protocol: UDP}, {containerPort: 80}], volumeMounts: [{name: w, mountPath: /b}, {name: v, mountPath: /a}]}]\n  volumes: [{name: w, emptyDir: {}}, {name: v, emptyDir: {}}]\n",
			want: map[string]Op{
				app + `.env[name="Z"].name`:                                   OpAdd,
				app + `.env[name="Z"].value`:                                  OpAdd,
				app + `.ports[containerPort=53,protocol="UDP"].containerPort`: OpAdd,
				app + `.ports[containerPort=53,protocol="UDP"].protocol`:      OpAdd,
				app + `.volumeMounts[mountPath="/b"].mountPath`:               OpAdd,
				app + `.volumeMounts[mountPath="/b"].name`:                    OpAdd,
				`spec.volumes[name="w"].name`:                                 OpAdd,
				`spec.volumes[name="w"].emptyDir`:                             OpAdd,
			},
		},
		{
			name:   "reorder is visible",
			before: "  initContainers: [{name: a, image: x}, {name: b, image: x}]\n",
			after:  "  initContainers: [{name: b, image: x}, {name: a, image: x}]\n",
			want:   map[string]Op{"spec.initContainers": OpReorder},
		},
		{
			name:   "reorder inside a list element is visible",
			before: "  containers: [{name: app, image: a, env: [{name: A}, {name: B}]}]\n",
			after:  "  containers: [{name: app, image: a, env: [{name: B}, {name: A}]}]\n",
			want:   map[string]Op{app + ".env": OpReorder},
		},
		{
			name:   "added empty value",
			before: "  volumes: [{name: v}]\n",
			after:  "  volumes: [{name: v, emptyDir: {}}]\n",
			want:   map[string]Op{`spec.volumes[name="v"].emptyDir`: OpAdd},
		},
		{
			name:   "removed empty value",
			before: "  volumes: [{name: v, emptyDir: {}}]\n",
			after:  "  volumes: [{name: v}]\n",
			want:   map[string]Op{`spec.volumes[name="v"].emptyDir`: OpRemove},
		},
		{
			name:   "omitted protocol equals TCP",
			before: "  containers: [{name: app, image: a, ports: [{containerPort: 80}]}]\n",
			after:  "  containers: [{name: app, image: a, ports: [{containerPort: 80, protocol: TCP}]}]\n",
		},
		{
			name:   "repeated keys",
			before: "  containers: [{name: app, image: a, env: [{name: A}, {name: A}]}]\n",
			after:  "  containers: [{name: app, image: b, env: [{name: A}, {name: A}]}]\n",
			want:   map[string]Op{app + ".image": OpChange},
		},
		{
			name:        "wrong type falls back to a diff without the schema",
			before:      "  containers: [{name: app, image: 1}]\n",
			after:       "  containers: [{name: app, image: b}]\n",
			want:        map[string]Op{app + ".image": OpChange},
			wantWarning: "expected string",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := Plan(parse(t, podHead+tt.before), parse(t, podHead+tt.after), testTC(t))
			if tt.want == nil {
				if len(plan) != 0 {
					t.Fatalf("expected no changes, got %+v", plan)
				}
				return
			}
			if len(plan) != 1 {
				t.Fatalf("expected one resource, got %+v", plan)
			}
			got := map[string]Op{}
			for _, f := range plan[0].Fields {
				got[f.Key()] = f.Op
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("fields mismatch\n got: %v\nwant: %v", got, tt.want)
			}
			if (tt.wantWarning == "") != (plan[0].Warning == "") || !strings.Contains(plan[0].Warning, tt.wantWarning) {
				t.Errorf("warning = %q, want %q", plan[0].Warning, tt.wantWarning)
			}
		})
	}
}

func TestSecretErrorsAreRedacted(t *testing.T) {
	const head = "apiVersion: v1\nkind: Secret\nmetadata: {name: s}\n"
	_, err := GenerateTerraformStyle(parse(t, head), parse(t, head+"stringData: {p: 12345678}\n"), testTC(t))
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), "12345678") {
		t.Errorf("error leaks the Secret value: %v", err)
	}
}

func TestReorderIgnoresRepeats(t *testing.T) {
	named := func(names ...string) list {
		var l list
		for _, name := range names {
			l = append(l, obj{"name": name})
		}
		return l
	}
	tests := []struct {
		name          string
		before, after list
		want          bool
	}{
		{"repeat removed", named("a", "a", "b"), named("a", "b"), false},
		{"repeat added", named("a", "b"), named("a", "b", "b"), false},
		{"reordered", named("a", "a", "b"), named("b", "a"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, got := reorder(nil, tt.before, tt.after, []string{"name"}); got != tt.want {
				t.Errorf("reordered = %v, want %v", got, tt.want)
			}
		})
	}
}
