//go:build js && wasm

// Package hogosurutoaster shows notifications (toasts) in a page, with hogosuru v2.
//
// The Toaster is a component: mount it once, then send it messages with AddMessage or
// CustomMessage, or from any part of the page, without its instance, with Notify and
// NotifyCustom (or the events hogosurutoaster-notify and hogosurutoaster-customnotify):
//
//	t := &hogosurutoaster.Toaster{Position: hogosurutoaster.FROMTOPRIGHT}
//	ui.Run(dom.Doc().Body(), t)
//	hogosurutoaster.Notify(hogosurutoaster.ToasterOk, "Saved")
//
// A message disappears after 4 seconds, at the end of its animation fadeout.
package hogosurutoaster

import (
	_ "embed"

	"github.com/realPy/hogosuru/v2/core"
	"github.com/realPy/hogosuru/v2/dom"
	"github.com/realPy/hogosuru/v2/signal"
	"github.com/realPy/hogosuru/v2/ui"
)

// The types of message of AddMessage and Notify.
const (
	ToasterError  = "error"
	ToasterWarn   = "warn"
	ToasterOk     = "ok"
	ToasterInfo   = "info"
	ToasterCustom = ""
)

// The positions of the toasts.
const (
	FROMTOPRIGHT = iota
	FROMTOPLEFT
	FROMBOTTOMRIGHT
	FROMBOTTOMLEFT
)

// The events listened on the document. The detail of NotifyEvent has type and message, the
// one of CustomNotifyEvent message, fontColor, backgroundColor, borderColor,
// materialDesignIcon and materialDesignIconColor.
const (
	NotifyEvent       = "hogosurutoaster-notify"
	CustomNotifyEvent = "hogosurutoaster-customnotify"
)

// IconFont is the style sheet of the icons (Material Icons).
const IconFont = "https://fonts.googleapis.com/icon?family=Material+Icons"

//go:embed toaster_style.css
var styleCSS string

//go:embed toaster_animate.css
var animateCSS string

var (
	nType           = core.N("type")
	nMessage        = core.N("message")
	nFontColor      = core.N("fontColor")
	nBackground     = core.N("backgroundColor")
	nBorderColor    = core.N("borderColor")
	nIcon           = core.N("materialDesignIcon")
	nIconColor      = core.N("materialDesignIconColor")
	nNotifyEvent    = core.N(NotifyEvent)
	nCustomNotifyEv = core.N(CustomNotifyEvent)
)

// Toaster is the component showing the toasts.
type Toaster struct {
	// Position is FROMTOPRIGHT (by default), FROMTOPLEFT, FROMBOTTOMRIGHT or FROMBOTTOMLEFT.
	Position int
	// NoIconFont does not add IconFont to the page (already there, or other icons).
	NoIconFont bool

	messages *signal.Signal[[]message]
	next     int
}

type message struct {
	id        int
	text      string
	class     string
	style     string
	icon      string
	iconStyle string
	textStyle string
}

const item = `<div $><i class="material-icons hogosurutoaster-icon" $><!--$--></i>` +
	`<div class="hogosurutoaster-text" $><!--$--></div></div>`

func (t *Toaster) list() *signal.Signal[[]message] {
	if t.messages == nil {
		// a new slice at each change: nil compares nothing, every Set is shown
		t.messages = signal.NewFunc[[]message](nil, nil)
	}
	return t.messages
}

// Mount adds the container of the toasts, its style, and listens to the events of the document.
func (t *Toaster) Mount(c *ui.Context) error {
	d := dom.Doc()
	head := d.Head()
	defer head.Release()

	style := dom.NewStyle()
	style.SetTextContent(styleCSS + animateCSS)
	if err := head.AppendChild(style); err != nil {
		style.Release()
		return err
	}
	c.Defer(func() { style.Remove(); style.Release() })

	if !t.NoIconFont {
		link := dom.NewLink()
		link.SetRel("stylesheet")
		link.SetHref(IconFont)
		if err := head.AppendChild(link); err != nil {
			link.Release()
			return err
		}
		c.Defer(func() { link.Remove(); link.Release() })
	}

	box := dom.NewDiv()
	box.SetID("hogosuru-toasters")
	switch t.Position {
	case FROMTOPLEFT:
		box.SetClassName("hogosuru-toasters-top-left")
	case FROMBOTTOMRIGHT:
		box.SetClassName("hogosuru-toasters-bottom-right")
	case FROMBOTTOMLEFT:
		box.SetClassName("hogosuru-toasters-bottom-left")
	default:
		box.SetClassName("hogosuru-toasters-top-right")
	}
	if err := c.Host.AppendChild(box); err != nil {
		box.Release()
		return err
	}
	c.Defer(func() { box.Remove(); box.Release() })

	l := ui.NewList[message, int](item)
	l.Attr(0, "class", func(m message) string { return m.class })
	l.Attr(0, "style", func(m message) string { return m.style })
	l.Attr(1, "style", func(m message) string { return m.iconStyle })
	l.Text(2, func(m message) string { return m.icon })
	l.Attr(3, "style", func(m message) string { return m.textStyle })
	l.Text(4, func(m message) string { return m.text })
	l.On(0, "animationend", func(m message, e dom.Event) {
		if a, ok := dom.As[dom.AnimationEvent](e); ok && a.AnimationName() == "fadeout" {
			t.remove(m.id)
		}
	})
	messages := t.list()
	if err := l.Mount(c, box, func(m message) int { return m.id }, messages.Get); err != nil {
		return err
	}

	if err := c.Scope.Listen(core.Document, nNotifyEvent, 0, func(ev core.Ref) {
		detail := dom.Wrap[dom.CustomEvent](ev).Detail()
		typ, err := detail.GetString(nType)
		if err != nil {
			return
		}
		text, _ := detail.GetString(nMessage)
		t.AddMessage(text, typ)
	}); err != nil {
		return err
	}

	return c.Scope.Listen(core.Document, nCustomNotifyEv, 0, func(ev core.Ref) {
		detail := dom.Wrap[dom.CustomEvent](ev).Detail()
		var v [6]string
		for i, n := range []*core.Name{nMessage, nFontColor, nBackground, nBorderColor, nIcon, nIconColor} {
			s, err := detail.GetString(n)
			if err != nil && i > 0 {
				return
			}
			v[i] = s
		}
		t.CustomMessage(v[0], v[1], v[2], v[3], v[4], v[5])
	})
}

func (t *Toaster) remove(id int) {
	t.list().Update(func(old []message) []message {
		n := make([]message, 0, len(old))
		for _, m := range old {
			if m.id != id {
				n = append(n, m)
			}
		}
		return n
	})
}

func (t *Toaster) add(text, fontColor, backgroundColor, borderColor, icon, iconColor, kind string) {
	m := message{
		text:      text,
		icon:      icon,
		iconStyle: "color: " + iconColor,
		textStyle: "color: " + fontColor,
	}
	t.next++
	m.id = t.next

	m.class = "hogosurutoaster hogosurutoastershow-right"
	if t.Position == FROMTOPLEFT || t.Position == FROMBOTTOMLEFT {
		m.class = "hogosurutoaster hogosurutoastershow-left"
	}
	if kind != "" {
		m.class += " hogosurutoaster-" + kind
	} else {
		m.style = "color: " + borderColor + "; background-color: " + backgroundColor
	}

	t.list().Update(func(old []message) []message {
		n := make([]message, 0, len(old)+1)
		return append(append(n, old...), m)
	})
}

// AddMessage shows a message of a type: ToasterError, ToasterWarn, ToasterOk or ToasterInfo.
// Another type is ignored.
func (t *Toaster) AddMessage(text string, kind string) {
	switch kind {
	case ToasterError:
		t.add(text, "black", "", "", "error", "red", kind)
	case ToasterWarn:
		t.add(text, "black", "", "", "warning", "orange", kind)
	case ToasterOk:
		t.add(text, "black", "", "", "done", "green", kind)
	case ToasterInfo:
		t.add(text, "black", "", "", "info", "blue", kind)
	}
}

// CustomMessage shows a message with its colors and its icon (a name of Material Icons).
func (t *Toaster) CustomMessage(text, fontColor, backgroundColor, borderColor, materialDesignIcon, materialDesignIconColor string) {
	t.add(text, fontColor, backgroundColor, borderColor, materialDesignIcon, materialDesignIconColor, "")
}

func dispatch(event string, detail core.Fields) error {
	ev, err := dom.NewCustomEvent(event, dom.CustomEventInit{Detail: detail.Arg()})
	if err != nil {
		return err
	}
	defer ev.Release()
	_, err = dom.Doc().DispatchEvent(ev)
	return err
}

// Notify sends a message to the Toaster of the page, without its instance.
func Notify(kind, text string) error {
	var f core.Fields
	f.Add(nType, core.String(kind))
	f.Add(nMessage, core.String(text))
	return dispatch(NotifyEvent, f)
}

// NotifyCustom sends a message with its colors and its icon to the Toaster of the page.
func NotifyCustom(text, fontColor, backgroundColor, borderColor, materialDesignIcon, materialDesignIconColor string) error {
	var f core.Fields
	f.Add(nMessage, core.String(text))
	f.Add(nFontColor, core.String(fontColor))
	f.Add(nBackground, core.String(backgroundColor))
	f.Add(nBorderColor, core.String(borderColor))
	f.Add(nIcon, core.String(materialDesignIcon))
	f.Add(nIconColor, core.String(materialDesignIconColor))
	return dispatch(CustomNotifyEvent, f)
}
