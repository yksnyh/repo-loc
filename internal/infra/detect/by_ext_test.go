package detect

import (
	"testing"

	"repoloc/internal/domain/model"
)

func TestByExtDetector(t *testing.T) {
	d := NewByExtDetector()
	cases := []struct {
		in   string
		want model.Language
	}{
		{"a.java", model.LangJava},
		{"a.kt", model.LangKotlin},
		{"a.swift", model.LangSwift},
		{"a.ts", model.LangTypeScript},
		{"a.tsx", model.LangTypeScript},
		{"a.js", model.LangJavaScript},
		{"a.json", model.LangJSON},
		{"a.yaml", model.LangYAML},
		{"a.yml", model.LangYAML},
		{"a.unknown", model.LangPlainText},
	}
	for _, c := range cases {
		if got := d.Detect(c.in); got != c.want {
			t.Fatalf("Detect(%q)=%q want %q", c.in, got, c.want)
		}
	}
}
