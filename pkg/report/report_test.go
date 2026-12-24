package report

import (
	"bytes"
	"html"
	"os"
	"regexp"
	"strings"
	"testing"

	"skiff/pkg/diff"
	"skiff/pkg/k8s"
)

func render(t *testing.T, before, after string) string {
	t.Helper()
	tc, err := k8s.NewTypeConverter("")
	if err != nil {
		t.Fatal(err)
	}
	b, err := k8s.ParseYAMLStream(strings.NewReader(before))
	if err != nil {
		t.Fatal(err)
	}
	a, err := k8s.ParseYAMLStream(strings.NewReader(after))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Write(&out, Input{BeforeName: "b.yaml", AfterName: "a.yaml", Resources: diff.Plan(b, a, tc)}); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../test/test-cases/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSecretValuesNeverRendered(t *testing.T) {
	const head = "apiVersion: v1\nkind: Secret\nmetadata:\n  name: s\n"
	old := head + `  annotations: {note: SENTINEL1, kubectl.kubernetes.io/last-applied-configuration: '{"data":"SENTINEL2"}'}
data: {k: SENTINEL3, gone: SENTINEL4}
stringData: {s: SENTINEL5}
`
	cur := head + `  annotations: {note: SENTINEL6}
data: {k: SENTINEL7}
stringData: {s: SENTINEL8, new: SENTINEL9}
`
	const list = "apiVersion: v1\nkind: List\nitems:\n"
	item := "- " + strings.ReplaceAll(strings.TrimSpace(cur), "\n", "\n  ") + "\n"
	for name, in := range map[string][2]string{
		"update":           {old, cur},
		"create":           {"", cur},
		"delete":           {old, ""},
		"inside a List":    {old, list + item},
		"wrong value type": {old, head + "stringData: {s: {SENTINELKEY: SENTINEL}, n: 5317531753}\n"},
		"data not a map":   {old, head + "data: SENTINEL\n"},
		"data is a list":   {old, head + "data: [{name: SENTINEL, value: SENTINEL}]\n"},
		"misspelled field": {old, head + "stringdata: {k: SENTINEL}\n"},
		"create, invalid":  {"", head + "data: [SENTINEL]\nstringData: {n: 5317531753}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			out := render(t, in[0], in[1])
			for _, leak := range []string{"SENTINEL", "5317531753"} {
				if i := strings.Index(out, leak); i >= 0 {
					t.Errorf("Secret value in HTML: %s", out[max(0, i-200):i+20])
				}
			}
			if !strings.Contains(out, masked) {
				t.Error("changed Secret values are not shown as changed")
			}
		})
	}
}

func TestValuesAreEscaped(t *testing.T) {
	const evil = `</script><script>alert(1)</script><img src=x onerror="alert(1)">'` + "`${1}"
	cm := func(name, value string) string {
		return "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: " + name + "\ndata:\n  '<img src=x>': |-\n    " + value + "\n"
	}
	out := render(t, cm("a", "x"), cm("a", evil)+"---\n"+cm("'<img src=y>'", evil))
	if strings.Contains(out, "<img") || strings.Count(out, "<script") != 2 {
		t.Error("manifest value rendered as markup")
	}
	if !strings.Contains(html.UnescapeString(out), `<img src=x onerror=`) {
		t.Error("escaped value missing from the report")
	}
}

func TestSelfContained(t *testing.T) {
	out := render(t, fixture(t, "report-before.yaml"), fixture(t, "report-after.yaml"))
	if m := regexp.MustCompile(`(?i)<(link|script|img|iframe)[^>]*(src|href)="(?:[^d]|d[^a])[^"]*"|@import|url\("?(?:[^"d]|d[^a])`).FindString(out); m != "" {
		t.Errorf("external reference: %s", m)
	}
	// The policy only allows the inline assets if they match their hashes.
	policy := html.UnescapeString(out)
	assets := regexp.MustCompile(`(?s)<(?:style|script)>(.*?)</(?:style|script)>`).FindAllStringSubmatch(out, -1)
	if len(assets) != 3 {
		t.Errorf("got %d inline assets, want 3", len(assets))
	}
	for _, m := range assets {
		if !strings.Contains(policy, "'"+cspHash(m[1])+"'") {
			t.Errorf("inline asset does not match its CSP hash: %.60s", m[1])
		}
	}
	if out != render(t, fixture(t, "report-before.yaml"), fixture(t, "report-after.yaml")) {
		t.Error("output is not deterministic")
	}
}

func TestServerWrittenFields(t *testing.T) {
	const cm = "apiVersion: v1\nkind: ConfigMap\nmetadata: {name: a%s}\n"
	out := render(t, strings.Replace(cm, "%s", "", 1), strings.Replace(cm, "%s", `, uid: u, resourceVersion: "5"`, 1))
	for _, want := range []string{"No changes</h1>", "1 more resource differs only", `class="resource update server"`, `Show server-written fields</span> <span class="n">2<`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestIdentical(t *testing.T) {
	in := fixture(t, "report-before.yaml")
	if out := render(t, in, in); !strings.Contains(out, "No changes</h1>") || strings.Contains(out, "<details") {
		t.Error("identical inputs should show only No changes")
	}
}

func TestDiffLines(t *testing.T) {
	var got []string
	for _, l := range diffLines("1\n2\n3\n4\n5\n6\nold\n8", "1\n2\n3\n4\n5\n6\nnew\n8") {
		got = append(got, l.Sign+l.Text)
	}
	if s := strings.Join(got, "|"); s != " ⋯| 4| 5| 6|-old|+new| 8" {
		t.Errorf("got %s", s)
	}
}

// The script and the template are separate files, so check that they agree.
func TestScriptIDsExist(t *testing.T) {
	ids := regexp.MustCompile(`\$\("([^"]+)"\)`).FindAllStringSubmatch(js, -1)
	if len(ids) == 0 {
		t.Fatal("no element lookups found in report.js")
	}
	for _, m := range ids {
		if !strings.Contains(pageTemplate, `id="`+m[1]+`"`) {
			t.Errorf("report.js uses #%s, which is not in the template", m[1])
		}
	}
}
