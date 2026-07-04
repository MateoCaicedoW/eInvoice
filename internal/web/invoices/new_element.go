package invoices

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func NewPage() g.Node {
	return h.Div(
		h.H1(h.Class("text-2xl font-bold mb-6"), g.Text("Nueva Factura Electrónica")),

		h.FormEl(
			h.Action("/invoices"),
			h.Method("POST"),
			h.Class("bg-white p-6 rounded shadow-sm border space-y-6"),

			h.FieldSet(
				h.Legend(h.Class("text-lg font-semibold text-gray-700"), g.Text("Emisor")),
				h.Div(h.Class("grid grid-cols-1 md:grid-cols-2 gap-4"),
					formInput("issuer_nit", "NIT", "", "123456789"),
					formInput("issuer_dv", "DV", "", "0"),
					formInput("issuer_business_name", "Razon Social", "", "Mi Empresa SAS"),
					formInput("issuer_address", "Direccion", "", "Calle 123 #45-67"),
					formInput("issuer_phone", "Telefono", "", "3001234567"),
					formInput("issuer_email", "Email", "", "empresa@ejemplo.com"),
				),
			),

			h.FieldSet(
				h.Legend(h.Class("text-lg font-semibold text-gray-700"), g.Text("Adquiriente")),
				h.Div(h.Class("grid grid-cols-1 md:grid-cols-2 gap-4"),
					formInput("receiver_nit", "NIT", "", "987654321"),
					formInput("receiver_dv", "DV", "", "1"),
					formInput("receiver_business_name", "Razon Social", "", "Cliente SAS"),
					formInput("receiver_address", "Direccion", "", "Av 987 #12-34"),
					formInput("receiver_phone", "Telefono", "", "3109876543"),
					formInput("receiver_email", "Email", "", "cliente@ejemplo.com"),
				),
			),

			h.FieldSet(
				h.Legend(h.Class("text-lg font-semibold text-gray-700"), g.Text("Detalle de Factura")),
				h.Div(h.Class("grid grid-cols-1 md:grid-cols-3 gap-4"),
					formInput("prefix", "Prefijo", "", "FAC"),
					formInput("number", "Numero", "", "1"),
					formInput("issue_date", "Fecha de Emision", "", "2026-06-29T10:00:00"),
				),

				h.Div(
					h.H3(h.Class("font-medium text-gray-700 mt-4 mb-2"), g.Text("Articulos")),
					h.Div(h.ID("line-items"), h.Class("space-y-2"),
						h.Div(h.Class("flex gap-2 items-end"),
							h.Div(h.Class("flex-1"),
								h.Label(h.Class("block text-xs text-gray-600"), g.Text("Descripcion")),
								h.Input(h.Type("text"), h.Name("items[0].description"), h.Class("w-full border rounded px-2 py-1 text-sm")),
							),
							h.Div(h.Class("w-20"),
								h.Label(h.Class("block text-xs text-gray-600"), g.Text("Cant.")),
								h.Input(h.Type("number"), h.Name("items[0].quantity"), h.Value("1"), h.Class("w-full border rounded px-2 py-1 text-sm")),
							),
							h.Div(h.Class("w-28"),
								h.Label(h.Class("block text-xs text-gray-600"), g.Text("Vr. Unit.")),
								h.Input(h.Type("text"), h.Name("items[0].unit_value"), h.Value("0"), h.Class("w-full border rounded px-2 py-1 text-sm")),
							),
						),
					),
					h.Button(h.Type("button"), h.Class("text-blue-600 text-sm mt-2 hover:text-blue-800"),
						g.Text("+ Agregar Articulo"),
					),
				),

				h.Div(h.Class("grid grid-cols-1 md:grid-cols-3 gap-4 mt-4"),
					formInput("subtotal", "Subtotal", "0", "0.00"),
					formInput("tax", "IVA (19%)", "0", "0.00"),
					formInput("total", "Total", "0", "0.00"),
				),
			),

			h.Div(h.Class("flex gap-4 justify-end"),
				h.A(h.Href("/invoices"), h.Class("bg-gray-200 text-gray-700 px-4 py-2 rounded hover:bg-gray-300"),
					g.Text("Cancelar"),
				),
				h.Button(h.Type("submit"), h.Class("bg-blue-600 text-white px-6 py-2 rounded hover:bg-blue-700"),
					g.Text("Generar Factura"),
				),
			),
		),
	)
}

func formInput(name, label, value, placeholder string) g.Node {
	return h.Div(
		h.Label(h.For(name), h.Class("block text-sm font-medium text-gray-700 mb-1"), g.Text(label)),
		h.Input(h.Type("text"), h.ID(name), h.Name(name), h.Value(value),
			h.Class("w-full border border-gray-300 rounded px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500"),
			h.Placeholder(placeholder),
		),
	)
}
