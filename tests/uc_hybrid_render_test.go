//go:build wasm

package html_test

import (
	"testing"

	"webtyp.com/dom"
	. "webtyp.com/html"
)

// DynamicComp uses ViewRenderer (DSL)
type DynamicComp struct {
	dom.Element
}

func (c *DynamicComp) Render() *dom.Element {
	return Div().ID("dynamic").Text("Dynamic Content")
}

func TestRenderDSLComponent(t *testing.T) {
	_ = SetupDOM(t)

	c := &DynamicComp{}
	dom.Render("root", c)

	_, ok := GetRef("dynamic")
	if !ok {
		t.Fatal("Dynamic component not rendered")
	}
}
