# hogosurutoaster v2

Notifications (toasts) for [hogosuru v2](https://github.com/realPy/hogosuru).

```sh
go get github.com/realPy/hogosurutoaster/v2
```

The Toaster is a component: mount it once in the page.

```go
t := &hogosurutoaster.Toaster{Position: hogosurutoaster.FROMTOPRIGHT}
if err := ui.Run(dom.Doc().Body(), t); err != nil {
	panic(err)
}

t.AddMessage("Saved", hogosurutoaster.ToasterOk)
t.CustomMessage("Hello World!", "white", "black", "black", "warning", "yellow")
```

Without the instance, from any part of the page:

```go
hogosurutoaster.Notify(hogosurutoaster.ToasterWarn, "Hello World!")
hogosurutoaster.NotifyCustom("Hello World!", "white", "black", "black", "warning", "yellow")
```

or in JavaScript, with the same events as v1:

```js
document.dispatchEvent(new CustomEvent("hogosurutoaster-notify", {detail: {type: "warn", message: "Hello World!"}}))
document.dispatchEvent(new CustomEvent("hogosurutoaster-customnotify", {detail: {message: "Hello World!", fontColor: "white", backgroundColor: "black", borderColor: "black", materialDesignIcon: "warning", materialDesignIconColor: "yellow"}}))
```

The types are `ToasterError`, `ToasterWarn`, `ToasterOk` and `ToasterInfo`; the positions
`FROMTOPRIGHT`, `FROMTOPLEFT`, `FROMBOTTOMRIGHT` and `FROMBOTTOMLEFT`. A message disappears after
4 seconds.

The icons are those of Material Icons, loaded from Google Fonts: set `NoIconFont` if the page
already has them. The ids and classes are those of v1 (`#hogosuru-toasters`, `.hogosurutoaster`,
`.hogosurutoaster-ok`...): a page may restyle them.

## From v1

| v1 | v2 |
|---|---|
| `github.com/realPy/hogosurutoaster` | `github.com/realPy/hogosurutoaster/v2` |
| `Toaster` returned as a `routing.Rendering` | `ui.Run(host, t)` or `c.Mount(host, t)` |
| `ToasterPosition` | `Position` |
| `customevent.New("hogosurutoaster-notify", ...)` | `Notify(kind, text)` |
| `SetText` | removed |

See [example](example).
