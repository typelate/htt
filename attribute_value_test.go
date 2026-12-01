package htt_test

import (
	"testing"

	"github.com/typelate/htt"
	"github.com/typelate/htt/lex"
)

// An attribute gives the span of its value without the quotes, and the
// quote it was written with. Its value parts keep the quotes, so that each
// node's String stays its source span.
func TestAttributeValueSpanAndQuote(t *testing.T) {
	for _, tt := range []struct {
		name  string
		src   string
		attr  string // the attribute's source, to find it by
		value string // the source between ValueStart and ValueEnd
		quote byte
	}{
		{name: "single-quoted", src: `<a class='select'>x</a>`, attr: `class='select'`, value: `select`, quote: '\''},
		{name: "double-quoted", src: `<a class="select">x</a>`, attr: `class="select"`, value: `select`, quote: '"'},
		{name: "an action in the middle", src: `<a href="/x?q={{.Q}}&amp;r=1">x</a>`, attr: `href="/x?q={{.Q}}&amp;r=1"`, value: `/x?q={{.Q}}&amp;r=1`, quote: '"'},
		{name: "empty", src: `<a title="">x</a>`, attr: `title=""`, value: ``, quote: '"'},
		{name: "only an action, quoted", src: `<a data-a="{{.A}}">x</a>`, attr: `data-a="{{.A}}"`, value: `{{.A}}`, quote: '"'},
		{name: "unquoted", src: `<a id=y>x</a>`, attr: `id=y`, value: `y`},
		{name: "only an action, unquoted", src: `<a href={{.Path}} id=y>x</a>`, attr: `href={{.Path}}`, value: `{{.Path}}`},
		{name: "unquoted text then an action", src: `<a href=/x/{{.ID}}>x</a>`, attr: `href=/x/{{.ID}}`, value: `/x/{{.ID}}`},
		{name: "a quote of the other kind inside", src: `<a title="it's">x</a>`, attr: `title="it's"`, value: `it's`, quote: '"'},
		{name: "spaces around the equals sign", src: `<a class = "select">x</a>`, attr: `class = "select"`, value: `select`, quote: '"'},
		{name: "a branch inside the value", src: `<a class="a {{if .B}}b{{end}}">x</a>`, attr: `class="a {{if .B}}b{{end}}"`, value: `a {{if .B}}b{{end}}`, quote: '"'},
		{name: "a value over two lines", src: "<a class=\"a\n  b\">x</a>", attr: "class=\"a\n  b\"", value: "a\n  b", quote: '"'},
	} {
		t.Run(tt.name, func(t *testing.T) {
			attr := findAttribute(t, tt.src, tt.attr)
			start, end := attr.ValueStart(), attr.ValueEnd()
			if start > end || int(end) > len(tt.src) {
				t.Fatalf("value span [%d,%d) is not inside the source of %d bytes", start, end, len(tt.src))
			}
			if got := tt.src[start:end]; got != tt.value {
				t.Errorf("source[ValueStart:ValueEnd] = %q, want %q", got, tt.value)
			}
			if got := attr.Quote(); got != tt.quote {
				t.Errorf("Quote() = %q, want %q", got, tt.quote)
			}
			if got := attr.String(); got != tt.attr {
				t.Errorf("String() = %q, want the source span %q", got, tt.attr)
			}
		})
	}
}

// An attribute with no value has an empty value span at its end.
func TestAttributeWithoutAValueHasAnEmptyValueSpan(t *testing.T) {
	const src = `<input hidden name="q">`
	attr := findAttribute(t, src, `hidden`)
	if attr.HasValue {
		t.Fatal("hidden has a value")
	}
	if start, end := attr.ValueStart(), attr.ValueEnd(); start != attr.End() || end != attr.End() {
		t.Errorf("value span = [%d,%d), want the empty span at the attribute's end %d", start, end, attr.End())
	}
	if got := attr.Quote(); got != 0 {
		t.Errorf("Quote() = %q, want 0", got)
	}
}

// findAttribute parses src with HTML structure and returns the attribute
// whose source is want.
func findAttribute(t *testing.T, src, want string) *htt.HTMLAttributeNode {
	t.Helper()
	tree, err := htt.ParseTree("t.gohtml", "t.gohtml", src, nil, lex.Options{
		ParseHTML: true, LeftDelim: "{{", RightDelim: "}}",
	})
	if err != nil {
		t.Fatal(err)
	}
	var found *htt.HTMLAttributeNode
	htt.Walk(tree, func(_ *htt.Tree, n htt.Node) {
		if attr, ok := n.(*htt.HTMLAttributeNode); ok && found == nil && src[attr.Start():attr.End()] == want {
			found = attr
		}
	})
	if found == nil {
		t.Fatalf("no attribute %q in %q", want, src)
	}
	return found
}

// A copied tree's attributes give the same value span as the original's.
func TestAttributeValueSpanOfACopy(t *testing.T) {
	const src = `<a class='select'>x</a>`
	tree, err := htt.ParseTree("t.gohtml", "t.gohtml", src, nil, lex.Options{ParseHTML: true, LeftDelim: "{{", RightDelim: "}}"})
	if err != nil {
		t.Fatal(err)
	}
	htt.Walk(tree.Copy(), func(_ *htt.Tree, n htt.Node) {
		attr, ok := n.(*htt.HTMLAttributeNode)
		if !ok {
			return
		}
		if got := src[attr.ValueStart():attr.ValueEnd()]; got != "select" || attr.Quote() != '\'' {
			t.Errorf("the copy's value is %q in %q, want select in '", got, attr.Quote())
		}
	})
}
