// Package report renders a plan as one self-contained HTML file.
package report

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"regexp"
	"sort"
	"strings"

	"sigs.k8s.io/structured-merge-diff/v7/fieldpath"
	"sigs.k8s.io/yaml"

	"skiff/pkg/diff"
)

//go:embed report.html.tmpl
var pageTemplate string

//go:embed theme.css
var themeCSS string

//go:embed report.css
var reportCSS string

//go:embed fonts/*.woff2
var fonts embed.FS

// css is the whole stylesheet with the fonts inlined.
var css = inlineFonts(themeCSS + reportCSS)

//go:embed theme.js
var themeJS string

//go:embed report.js
var js string

var page = template.Must(template.New("report").Parse(pageTemplate))

const masked = "(sensitive value)"

// Input describes the plan to render.
type Input struct {
	BeforeName string
	AfterName  string
	Resources  []diff.Resource
	Warnings   []string
}

type pageView struct {
	Input
	CSS                  template.CSS
	ThemeJS, JS          template.JS
	CSSHash              string
	ThemeJSHash, JSHash  string
	Add, Change, Destroy int
	ServerOnly           int // resources that differ only in server-written fields
	ServerFields         int
	Kinds, Namespaces    []string
	Rows                 []resourceView
}

type resourceView struct {
	diff.Resource
	Symbol     string
	ServerOnly bool
	Shown      int // fields visible by default
	Rows       []fieldView
}

type fieldView struct {
	Path     string
	Op       diff.Op
	Server   bool
	Masked   bool
	From, To string
	Lines    []line // set instead of From and To for multi-line changes
}

// HasFrom and HasTo report which sides of the change exist.
func (f fieldView) HasFrom() bool { return f.Op != diff.OpAdd }
func (f fieldView) HasTo() bool   { return f.Op != diff.OpRemove }

// Write renders the report. Nothing is written to w if rendering fails.
func Write(w io.Writer, in Input) error {
	v := pageView{
		Input:       in,
		CSS:         template.CSS(css),    //nolint:gosec // embedded asset
		ThemeJS:     template.JS(themeJS), //nolint:gosec // embedded asset
		JS:          template.JS(js),      //nolint:gosec // embedded asset
		CSSHash:     cspHash(css),
		ThemeJSHash: cspHash(themeJS),
		JSHash:      cspHash(js),
	}
	kinds, namespaces := map[string]bool{}, map[string]bool{}
	for _, r := range in.Resources {
		row := newResourceView(r)
		v.Rows = append(v.Rows, row)
		v.ServerFields += len(row.Rows) - row.Shown
		kinds[r.Kind] = true
		namespaces[r.Namespace] = true
		switch {
		case row.ServerOnly:
			v.ServerOnly++
		case r.Action == "create":
			v.Add++
		case r.Action == "delete":
			v.Destroy++
		default:
			v.Change++
		}
	}
	v.Kinds, v.Namespaces = sortedKeys(kinds), sortedKeys(namespaces)
	sort.SliceStable(v.Rows, func(i, j int) bool {
		a, b := v.Rows[i], v.Rows[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Namespace != b.Namespace {
			return a.Namespace < b.Namespace
		}
		return a.Name < b.Name
	})

	var buf bytes.Buffer
	if err := page.Execute(&buf, v); err != nil {
		return fmt.Errorf("failed to render report: %w", err)
	}
	_, err := buf.WriteTo(w)
	return err
}

func newResourceView(r diff.Resource) resourceView {
	v := resourceView{
		Resource: r,
		Symbol:   map[string]string{"create": "+", "delete": "−", "update": "~"}[r.Action],
	}
	if r.Secret {
		v.Rows = secretFields(r.Fields)
	} else {
		for _, f := range r.Fields {
			v.Rows = append(v.Rows, newFieldView(f))
		}
	}
	// The raw fields must not be reachable from the template.
	v.Fields = nil
	for _, f := range v.Rows {
		if !f.Server {
			v.Shown++
		}
	}
	v.ServerOnly = r.Action == "update" && v.Shown == 0
	return v
}

func newFieldView(f diff.Field) fieldView {
	v := fieldView{Path: f.Key(), Op: f.Op, Server: serverWritten(f.Path)}
	if f.Op == diff.OpReorder {
		v.From, v.To = orderText(f.From), orderText(f.To)
		return v
	}
	if v.HasFrom() {
		v.From = format(f.From)
	}
	if v.HasTo() {
		v.To = format(f.To)
	}
	if v.HasFrom() && v.HasTo() && strings.Contains(v.From+v.To, "\n") {
		v.Lines = diffLines(v.From, v.To)
	}
	return v
}

// secretFields masks every value of a Secret except those known to be safe.
func secretFields(fields []diff.Field) []fieldView {
	var views []fieldView
	for _, f := range fields {
		if secretFieldSafe(f.Path) {
			views = append(views, newFieldView(f))
			continue
		}
		v := fieldView{Path: maskedPath(f.Path), Op: f.Op, Server: serverWritten(f.Path), Masked: true}
		if v.HasFrom() {
			v.From = masked
		}
		if v.HasTo() {
			v.To = masked
		}
		// Several fields can collapse into one masked path.
		if n := len(views); n > 0 && views[n-1].Masked && views[n-1].Path == v.Path {
			if views[n-1].Op != v.Op {
				v.Op, v.From, v.To = diff.OpChange, masked, masked
			}
			views[n-1] = v
			continue
		}
		views = append(views, v)
	}
	return views
}

func fieldName(p fieldpath.Path, i int) string {
	if i < len(p) && p[i].FieldName != nil {
		return *p[i].FieldName
	}
	return ""
}

func secretFieldSafe(p fieldpath.Path) bool {
	switch fieldName(p, 0) {
	case "type", "immutable":
		return len(p) == 1
	case "metadata":
		name := fieldName(p, 1)
		return name != "" && name != "annotations"
	}
	return false
}

// maskedPath stops at the data key or annotation name, because anything deeper
// is part of the value.
func maskedPath(p fieldpath.Path) string {
	depth := 2
	if fieldName(p, 0) == "metadata" {
		depth = 3
	}
	n := 0
	for n < len(p) && n < depth && p[n].FieldName != nil {
		n++
	}
	return diff.Field{Path: p[:n]}.Key()
}

// serverWritten reports whether the API server or a controller owns the field.
func serverWritten(p fieldpath.Path) bool {
	switch fieldName(p, 0) {
	case "status":
		return true
	case "metadata":
		switch fieldName(p, 1) {
		case "managedFields", "resourceVersion", "uid", "generation", "creationTimestamp":
			return true
		case "annotations":
			switch fieldName(p, 2) {
			case "kubectl.kubernetes.io/last-applied-configuration",
				"deployment.kubernetes.io/revision",
				"deployment.kubernetes.io/revision-history":
				return true
			}
		}
	}
	return false
}

// format renders a value: quoted strings, so "1" and 1 differ; plain text for
// multi-line strings; YAML for objects and lists.
func format(v interface{}) string {
	var text string
	switch t := v.(type) {
	case string:
		if strings.Contains(strings.TrimSuffix(t, "\n"), "\n") {
			text = t
			break
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(t); err != nil {
			return fmt.Sprintf("%q", t)
		}
		text = strings.TrimSuffix(buf.String(), "\n")
	case nil:
		text = "null"
	default:
		out, err := yaml.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		text = strings.TrimSuffix(string(out), "\n")
	}
	return strings.ReplaceAll(text, "\r", "␍")
}

func orderText(v interface{}) string {
	ids, _ := v.([]string)
	rows := make([]string, len(ids))
	for i, id := range ids {
		rows[i] = fmt.Sprintf("%d. %s", i+1, id)
	}
	return strings.Join(rows, "\n")
}

// inlineFonts replaces url("fonts/NAME") with the font as a data URI.
func inlineFonts(s string) string {
	return regexp.MustCompile(`url\("(fonts/[^"]+)"\)`).ReplaceAllStringFunc(s, func(m string) string {
		data, err := fonts.ReadFile(strings.TrimSuffix(strings.TrimPrefix(m, `url("`), `")`))
		if err != nil {
			panic(err) // the stylesheet names a font that is not embedded
		}
		return `url("data:font/woff2;base64,` + base64.StdEncoding.EncodeToString(data) + `")`
	})
}

func cspHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
