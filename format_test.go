package main

import (
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// boxSample is what copying a table from a terminal gives.
const boxSample = `建议规则（30 天内满足任一条就算疑似中介）：

┌──────────────────────────────────────┬────────┬──────────┐
│                 规则                 │  账号  │ 帖子占比 │
├──────────────────────────────────────┼────────┼──────────┤
│ 同一联系方式被 3 个以上账号使用      │ 1,279  │ 18.8%    │
├──────────────────────────────────────┼────────┼──────────┤
│ 2 个账号共用，且发了 2 套以上不同房  │ 107    │ 1.9%     │
│ 源                                   │        │          │
├──────────────────────────────────────┼────────┼──────────┤
│ 合计（去重）                         │ 1,649  │ 27.9%    │
└──────────────────────────────────────┴────────┴──────────┘`

func TestLooksMarkdown(t *testing.T) {
	for name, c := range map[string]struct {
		text string
		want bool
	}{
		"box table":        {boxSample, true},
		"table":            {"结果：\n\n| a | b |\n|---|:-:|\n| 1 | 2 |\n", true},
		"fence":            {"Run this:\n\n```sh\nmake build\n```\n", true},
		"code in a fence":  {"用法\n\n```go\nx := 1\ny := 2\nfoo(x, y)\nreturn\n```\n", true},
		"headings":         {"# 标题\n\n正文\n\n## 小节\n\n正文\n", true},
		"heading and list": {"## 改动\n\n- 一\n- 二\n", true},
		"bold and list":    {"这是**重点**：\n\n1. 一\n2. 二\n", true},
		"task":             {"- [ ] 买菜\n- [x] 洗碗\n", true},
		"link":             {"看[文档](https://example.com/a)。", true},
		"front matter":     {"---\ntitle: x\n---\n\n# 标题\n\n正文 `code`\n\n正文\n\n正文\n\n正文\n\n正文\n", true},

		"empty":      {"", false},
		"prose":      {"今天开会说了三件事。\n\n第一件是排期。\n", false},
		"one list":   {"买：\n- 牛奶\n- 面包\n", false},
		"one box":    {"┌────┐\n│ hi │\n└────┘", false},
		"cut table":  {strings.Join(strings.Split(boxSample, "\n")[2:6], "\n"), false},
		"python":     {"# Load the data\n\nimport os\n\n# - one\n# - two\ndef f(a, b):\n    \"\"\"Uses `a`.\"\"\"\n    return a**b\n", false},
		"shell":      {"# Install\nbrew install foo\n\n# Run `foo`\nfoo --all\n", false},
		"shebang":    {"#!/bin/sh\n# **x**\n\n## y\n\n- a\n- b\n", false},
		"yaml":       {"# Config\n\nname: ci\non: push\njobs:\n  build:\n    steps:\n      - uses: a\n      - uses: b\n", false},
		"json":       {"{\n  \"a\": \"**b** `c`\",\n  \"d\": [\"[x](https://y)\"]\n}\n", false},
		"go":         {"package main\n\n// Run `x`:\n// - a\n// - b\nfunc main() {\n\tprintln(a[i](b))\n}\n", false},
		"diff":       {"diff --git a/x b/x\n@@ -1 +1 @@\n- a\n- b\n+ **c**\n", false},
		"javadoc":    {"/**\n * Does **this**:\n * - a\n */\nclass A {\n  int b;\n}\n", false},
		"psql":       {" id | name\n----+------\n  1 | a\n", false},
		"dotenv":     {"# Keys\n\nA_KEY=1\nB_KEY=`x`\n", false},
		"math in py": {"x = 2**3\ny = x**2 + z**2\n", false},
	} {
		if got := looksMarkdown(c.text); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

func TestPreviewText(t *testing.T) {
	want := `建议规则（30 天内满足任一条就算疑似中介）：


| 规则 | 账号 | 帖子占比 |
| --- | --- | --- |
| 同一联系方式被 3 个以上账号使用 | 1,279 | 18.8% |
| 2 个账号共用，且发了 2 套以上不同房源 | 107 | 1.9% |
| 合计（去重） | 1,649 | 27.9% |
`
	if got := previewText(boxSample); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	// One border, below the header: a row a line.
	got := previewText("  ╭───┬─────╮\n  │ a │ b   │\n  ├───┼─────┤\n  │ 1 │ x|y │\n  │   │ on  │\n  │ 2 │ z   │\n  ╰───┴─────╯\nend")
	if want := "\n  | a | b |\n  | --- | --- |\n  | 1 | x\\|y on |\n  | 2 | z |\n\nend"; got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	for _, same := range []string{"```\n" + boxSample + "\n```\n", "┌────┐\n│ hi │\n└────┘", "┌─┬─┐\n│ a │ b │\n", "plain"} {
		if got := previewText(same); got != same {
			t.Errorf("changed %q to %q", same, got)
		}
	}
}

func untitledView(t *testing.T) *docView {
	locale := appLocale
	appLocale = func() string { return "en" }
	t.Cleanup(func() { appLocale = locale })
	v := &docView{st: &editor.State{Buffer: editor.NewBuffer("")}, detectVersion: noVersion, blank: true}
	v.applyPath("")
	v.detectFormat()
	v.applySettings()
	return v
}

// Markdown pasted in an empty untitled document shows its preview; the
// status bar's menu sets another format, and goes back.
func TestUntitledMarkdown(t *testing.T) {
	v := untitledView(t)
	tt := ui.NewTester(func(c *ui.Context) { v.show(c, mygo.DocumentState{}) }, 720, 420)
	tt.SetScale(2)
	tt.Frame()
	if v.markdown || !tt.HasText("Plain Text") {
		t.Fatalf("empty: markdown %v, %q", v.markdown, tt.Texts())
	}
	tt.SetClipboard(boxSample)
	tt.Command("paste")
	tt.Frame()
	if v.st.Buffer.String() != boxSample {
		t.Fatalf("not pasted: %q", v.st.Buffer.String())
	}
	if !v.markdown || v.mode != modePreview || !tt.HasText("同一联系方式被 3 个以上账号使用") {
		t.Fatalf("pasted: markdown %v mode %v, %q", v.markdown, v.mode, tt.Texts())
	}
	shot(t, tt, "QE_FORMAT_SHOT")

	choose := func(label, item string) {
		t.Helper()
		if err := tt.Click("Format: " + label); err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(tt.Menu(), func(s string) bool { return strings.Contains(s, item) }) {
			t.Fatalf("no %q in %q", item, tt.Menu())
		}
		if err := tt.ChooseMenuItem(item); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	choose("Markdown", "Plain Text")
	if v.markdown || v.mode != modeSource || v.st.Buffer.Language() != nil || !v.st.Focused() {
		t.Fatalf("plain text: markdown %v mode %v focused %v", v.markdown, v.mode, v.st.Focused())
	}
	tt.Type("x") // the choice stays as the text changes
	tt.Frame()
	if v.markdown {
		t.Fatal("detected again after plain text was chosen")
	}
	tt.Key(0, ui.KeyBackspace)
	choose("Plain Text", "Go")
	if l := v.st.Buffer.Language(); l == nil || l.Name != "Go" {
		t.Fatalf("Go: %v", l)
	}
	choose("Go", "Automatic")
	if !v.markdown || v.mode != modePreview || v.chosen {
		t.Fatalf("automatic: markdown %v mode %v", v.markdown, v.mode)
	}
}

// Markdown typed shows its controls, without taking the editor away, and
// stays Markdown until the text is deleted.
func TestTypedMarkdown(t *testing.T) {
	v := untitledView(t)
	tt := ui.NewTester(func(c *ui.Context) { v.show(c, mygo.DocumentState{}) }, 720, 420)
	tt.Frame()
	for _, r := range "**重点** 和 `code`" {
		tt.Type(string(r))
	}
	tt.Frame()
	if !v.markdown || v.mode != modeSource || !v.st.Focused() {
		t.Fatalf("typed %q: markdown %v mode %v focused %v", v.st.Buffer.String(), v.markdown, v.mode, v.st.Focused())
	}
	v.st.Buffer.Set("plain")
	tt.Frame()
	if !v.markdown {
		t.Fatal("no longer Markdown while edited")
	}
	v.st.Buffer.Set("")
	tt.Frame()
	if v.markdown {
		t.Fatal("still Markdown without text")
	}
}

// Saving keeps the format detected or chosen when the name tells none.
func TestFormatOfSavedName(t *testing.T) {
	v := untitledView(t)
	v.st.Buffer.Set("# 标题\n\n- 一\n- 二\n")
	v.detectFormat()
	if v.applyPath("/tmp/Untitled.txt"); !v.markdown || v.mode != modePreview {
		t.Fatal("saved as .txt: no longer Markdown")
	}
	if v.applyPath("/tmp/a.go"); v.markdown || v.st.Buffer.Language().Name != "Go" {
		t.Fatal("saved as .go: not Go")
	}
	if v.applyPath("/tmp/a.txt"); v.markdown || v.st.Buffer.Language() != nil {
		t.Fatal("renamed to .txt: not plain text")
	}
}

func BenchmarkLooksMarkdown(b *testing.B) {
	text := strings.Repeat("今天开会说了 three things, a long line of prose without any marks.\n", 300)[:headSize]
	for b.Loop() {
		looksMarkdown(text)
	}
}

// shot writes what tt shows, light over dark, to the file env names.
func shot(t *testing.T, tt *ui.Tester, env string) {
	t.Helper()
	out := os.Getenv(env)
	if out == "" {
		return
	}
	light := tt.Image()
	tt.SetDark(true)
	tt.Frame()
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, stack(light, tt.Image()))
	tt.SetDark(false)
	tt.Frame()
}
