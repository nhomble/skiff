package k8s

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestParseList(t *testing.T) {
	cm := func(name string) string {
		return `{"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "` + name + `"}}`
	}
	list := func(items string) string {
		return `{"apiVersion": "v1", "kind": "List", "items": ` + items + `}`
	}
	tests := []struct {
		name, input string
		want, dups  []string
		wantErr     bool
	}{
		{name: "json", input: list("[" + cm("a") + "," + cm("b") + "]"), want: []string{"a", "b"}},
		{name: "yaml", input: "apiVersion: v1\nkind: List\nitems:\n- " + cm("a") + "\n---\n" + cm("b"), want: []string{"a", "b"}},
		{name: "nested", input: list("[" + list("["+cm("a")+"]") + "]"), want: []string{"a"}},
		{name: "empty", input: list("[]")},
		{name: "null items", input: list("null")},
		{name: "duplicates", input: list("[" + cm("a") + "," + cm("a") + "]"), want: []string{"a"}, dups: []string{"a"}},
		{name: "items not a list", input: list(`"x"`), wantErr: true},
		{name: "item not an object", input: list(`["x"]`), wantErr: true},
	}
	keys := func(names []string) []string {
		var out []string
		for _, n := range names {
			out = append(out, "v1/ConfigMap/default/"+n)
		}
		return out
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			objects, dups, err := ParseYAMLStreamDuplicates(strings.NewReader(tt.input))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			var got []string
			for k := range objects {
				got = append(got, k)
			}
			sort.Strings(got)
			if !reflect.DeepEqual(got, keys(tt.want)) || !reflect.DeepEqual(dups, keys(tt.dups)) {
				t.Errorf("got %v duplicates %v", got, dups)
			}
		})
	}
}
