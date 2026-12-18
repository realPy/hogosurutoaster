//go:build js && wasm

package main

import (
	"github.com/realPy/hogosuru/v2/dom"
	"github.com/realPy/hogosuru/v2/signal"
	"github.com/realPy/hogosuru/v2/ui"
	"github.com/realPy/hogosurutoaster/v2"
)

type Demo struct {
	Text  *signal.Signal[string] `hogosuru:"input" prop:"value"`
	Kind  *signal.Signal[string] `hogosuru:"select" prop:"value"`
	Toast dom.HTMLButtonElement  `hogosuru:"button" on:"click:Send"`

	toaster *hogosurutoaster.Toaster
}

func (d *Demo) Mount(c *ui.Context) error {
	if err := c.Render(`<div id="global-container"><button>Toast!</button><input type="text" value="Hello World!">`+
		`<select><option value="error">Error</option><option value="warn">Warn</option>`+
		`<option value="ok">Ok</option><option value="info">Info</option>`+
		`<option value="home">custom</option></select></div>`, d); err != nil {
		return err
	}
	_, err := c.Mount(dom.Doc().Body(), d.toaster)
	return err
}

func (d *Demo) Send(dom.PointerEvent) {
	if d.Kind.Peek() == "home" {
		d.toaster.CustomMessage(d.Text.Peek(), "green", "white", "red", "home", "blue")
		return
	}
	d.toaster.AddMessage(d.Text.Peek(), d.Kind.Peek())
}

func main() {
	demo := &Demo{toaster: &hogosurutoaster.Toaster{Position: hogosurutoaster.FROMTOPRIGHT}}
	if err := ui.Run(dom.Doc().Body(), demo); err != nil {
		panic(err)
	}
	select {}
}
