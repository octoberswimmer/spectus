package main

import (
	"github.com/octoberswimmer/masc"
	"github.com/octoberswimmer/masc/elem"

	"github.com/octoberswimmer/spectus/internal/markdown"
)

// cachedView calls RenderFn only when Version differs from the Version of
// its previous render. Otherwise masc leaves the existing DOM in place and
// skips building and reconciling the subtree, including the removal and
// re-registration of every event listener in it.
type cachedView struct {
	masc.Core
	Version  uint64                                         `masc:"prop"`
	RenderFn func(send func(masc.Msg)) masc.ComponentOrHTML `masc:"prop"`
}

func (v *cachedView) Render(send func(masc.Msg)) masc.ComponentOrHTML {
	return v.RenderFn(send)
}

func (v *cachedView) SkipRender(prev masc.Component) bool {
	p, ok := prev.(*cachedView)
	return ok && p.Version == v.Version
}

// cachedRegion wraps a cachedView in an element with display: contents so
// that the view is the only child of its parent. masc does not record a
// skipped component as the last rendered child, so a sibling that appears
// after a skipped component could otherwise be inserted at the wrong position.
func cachedRegion(version uint64, render func(send func(masc.Msg)) masc.ComponentOrHTML) masc.ComponentOrHTML {
	return elem.Div(
		masc.Markup(masc.Style("display", "contents")),
		&cachedView{Version: version, RenderFn: render},
	)
}

// markdownCacheLimit is the number of entries in the current generation of a
// markdownCache before it is moved to the previous generation.
const markdownCacheLimit = 512

// markdownCache memoizes markdown.ToHTML. It holds at most two generations of
// markdownCacheLimit entries; an entry found in the previous generation is
// copied to the current one, so entries used since the last rotation are kept.
type markdownCache struct {
	current  map[string]string
	previous map[string]string
}

func (c *markdownCache) ToHTML(src string) string {
	if html, ok := c.current[src]; ok {
		return html
	}
	html, ok := c.previous[src]
	if !ok {
		html = markdown.ToHTML(src)
	}
	if c.current == nil || len(c.current) >= markdownCacheLimit {
		c.previous = c.current
		c.current = make(map[string]string)
	}
	c.current[src] = html
	return html
}
