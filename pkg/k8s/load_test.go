package k8s

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func configMap(name, value string) string {
	return "apiVersion: v1\nkind: ConfigMap\nmetadata: {name: " + name + "}\ndata: {k: " + value + "}"
}

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadDirectory(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a.yaml":          configMap("a", "1"), // no trailing newline or separator
		"b.yml":           configMap("b", "1") + "\n---\n" + configMap("b2", "1"),
		"sub/deep/c.json": `{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"c"}}`,
		"empty.yaml":      "# nothing here\n",
		"README.md":       "not a manifest",
		".hidden.yaml":    "not: a manifest",
		".git/x.yaml":     "not: a manifest",
	})
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{dir, dir + "/", link} {
		objects, warnings, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for key := range objects {
			got = append(got, strings.TrimPrefix(key, "v1/ConfigMap/default/"))
		}
		sort.Strings(got)
		if want := []string{"a", "b", "b2", "c"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Load(%s) = %v, want %v", path, got, want)
		}
		if len(warnings) != 0 {
			t.Errorf("unexpected warnings: %v", warnings)
		}
	}
}

func TestLoadDirectoryDuplicate(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"1.yaml": configMap("a", "first"),
		"2.yaml": configMap("a", "last"),
	})
	objects, warnings, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	data := objects["v1/ConfigMap/default/a"]["data"].(map[string]interface{})
	if data["k"] != "last" {
		t.Errorf("got %v, want the object from the last file", data["k"])
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], filepath.Join(dir, "2.yaml")) {
		t.Errorf("want one warning naming 2.yaml, got %v", warnings)
	}
}

// Files that need rendering first must stop with an error, not be skipped.
func TestLoadDirectoryRejectsOtherFiles(t *testing.T) {
	for name, text := range map[string]string{
		"values.yaml":        "replicas: 3\n",
		"kustomization.yaml": "apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\nresources: [a.yaml]\n",
		"template.yaml":      "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: {{ .Release.Name }}\n",
	} {
		dir := writeFiles(t, map[string]string{"a.yaml": configMap("a", "1"), "sub/" + name: text})
		_, _, err := Load(dir)
		if err == nil || !strings.Contains(err.Error(), filepath.Join(dir, "sub", name)) {
			t.Errorf("%s: want an error naming the file, got %v", name, err)
		}
	}
}

func TestLoadMissing(t *testing.T) {
	if _, _, err := Load(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("want an error for a missing path")
	}
}
