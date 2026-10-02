//go:build !js

package main

import (
	"strings"
	"testing"

	html "github.com/gost-dom/browser/html"
	"github.com/octoberswimmer/masc"
	"github.com/octoberswimmer/masc/elem"

	"github.com/octoberswimmer/spectus/internal/markdown"
)

type bumpVersion struct{}

type typeInForm struct{ value string }

// cachedViewHost renders a form field that changes on every message and a
// cachedView that should only re-render when version changes.
type cachedViewHost struct {
	masc.Core
	version     uint64
	formValue   string
	renderCount int
}

func (h *cachedViewHost) Init() masc.Cmd { return nil }

func (h *cachedViewHost) Update(msg masc.Msg) (masc.Model, masc.Cmd) {
	switch msg := msg.(type) {
	case bumpVersion:
		h.version++
	case typeInForm:
		h.formValue = msg.value
	}
	return h, nil
}

func (h *cachedViewHost) Render(send func(masc.Msg)) masc.ComponentOrHTML {
	return elem.Div(
		elem.Span(masc.Markup(masc.Attribute("id", "form"), masc.Attribute("data-value", h.formValue))),
		cachedRegion(h.version, func(send func(masc.Msg)) masc.ComponentOrHTML {
			h.renderCount++
			return elem.Div(masc.Markup(masc.Attribute("id", "board"), masc.Attribute("data-value", h.formValue)))
		}),
	)
}

func renderCachedViewHost(t *testing.T, msgs ...masc.Msg) (html.Window, *cachedViewHost) {
	t.Helper()
	win, err := html.NewWindowReader(strings.NewReader("<!DOCTYPE html><html><body><div id=\"root\"></div></body></html>"))
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	masc.UseGostDOM(win)
	root, err := win.Document().QuerySelector("#root")
	if err != nil || root == nil {
		t.Fatalf("root not found: %v", err)
	}
	host := &cachedViewHost{}
	program := masc.NewProgram(host, masc.RenderTo(masc.WrapGostNode(root)))
	done := make(chan error)
	go func() {
		_, err := program.Run()
		done <- err
	}()
	for _, msg := range msgs {
		program.Send(msg)
	}
	program.Send(masc.Quit())
	if err := <-done; err != nil {
		t.Fatalf("program error: %v", err)
	}
	return win, host
}

func valueOf(t *testing.T, win html.Window, selector string) string {
	t.Helper()
	el, err := win.Document().QuerySelector(selector)
	if err != nil || el == nil {
		t.Fatalf("%s not found: %v", selector, err)
	}
	value, _ := el.GetAttribute("data-value")
	return value
}

func TestCachedViewSkipsRenderWhenVersionUnchanged(t *testing.T) {
	win, host := renderCachedViewHost(t, typeInForm{"a"}, typeInForm{"ab"}, typeInForm{"abc"})

	if host.renderCount != 1 {
		t.Errorf("expected cached view to render once, rendered %d times", host.renderCount)
	}
	if got := valueOf(t, win, "#form"); got != "abc" {
		t.Errorf("expected form to show %q, got %q", "abc", got)
	}
	if got := valueOf(t, win, "#board"); got != "" {
		t.Errorf("expected board to keep its first render, got %q", got)
	}
}

func TestCachedViewRendersWhenVersionChanges(t *testing.T) {
	win, host := renderCachedViewHost(t, typeInForm{"abc"}, bumpVersion{})

	if host.renderCount != 2 {
		t.Errorf("expected cached view to render twice, rendered %d times", host.renderCount)
	}
	if got := valueOf(t, win, "#board"); got != "abc" {
		t.Errorf("expected board to show %q, got %q", "abc", got)
	}
}

func TestMarkdownCacheReturnsSameHTMLAsMarkdownPackage(t *testing.T) {
	var c markdownCache
	src := "**bold** and `code`"
	want := markdown.ToHTML(src)
	for i := 0; i < 2; i++ {
		if got := c.ToHTML(src); got != want {
			t.Errorf("call %d: expected %q, got %q", i, want, got)
		}
	}
}

func TestMarkdownCacheKeepsEntriesUsedSinceLastRotation(t *testing.T) {
	var c markdownCache
	c.ToHTML("kept")
	for i := 0; i < markdownCacheLimit; i++ {
		c.ToHTML(strings.Repeat("x", i+1))
	}
	if _, ok := c.previous["kept"]; !ok {
		t.Fatal("expected entry to move to the previous generation after rotation")
	}
	c.ToHTML("kept")
	if _, ok := c.current["kept"]; !ok {
		t.Error("expected entry found in the previous generation to be copied to the current one")
	}
	if len(c.current)+len(c.previous) > 2*markdownCacheLimit {
		t.Errorf("expected at most %d entries, got %d", 2*markdownCacheLimit, len(c.current)+len(c.previous))
	}
}
