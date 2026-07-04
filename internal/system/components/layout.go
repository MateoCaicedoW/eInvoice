package components

import (
	"factura-electronica/internal/system/assets"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

func Page(title string, content g.Node) g.Node {
	return HTML5(HTML5Props{
		Title:    title,
		Language: "es",
		Head: g.Group{
			Meta(Charset("utf-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1.0")),
			// Link(Rel("stylesheet"), Href(assets.Manager.Path("/public/application.css"))),
			Script(Src("https://unpkg.com/htmx.org@2.0.0")),
			Script(Src("https://unpkg.com/@hotwired/stimulus@3.2.2/dist/stimulus.umd.js")),
			Script(Src(assets.Manager.Path("/public/controllers/index.js"))),
			Script(Src("https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4")),
		},
		Body: g.Group{
			NavBar(),
			Div(Class("container mx-auto px-4 py-8"), content),
		},
	})
}

func NavBar() g.Node {
	return Nav(Class("bg-white shadow-sm border-b"),
		Div(Class("container mx-auto px-4 py-3 flex items-center justify-between"),
			A(Href("/"), Class("text-xl font-bold text-blue-600"),
				g.Text("FacturaElectrónica"),
			),
			Div(Class("flex gap-4"),
			A(Href("/invoices"), Class("text-gray-600 hover:text-blue-600"),
				g.Text("Facturas"),
			),
			A(Href("/invoices/new"), Class("bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 no-underline"),
					g.Text("Nueva Factura"),
				),
			),
		),
	)
}
