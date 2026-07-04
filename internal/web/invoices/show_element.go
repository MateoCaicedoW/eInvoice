package invoices

import (
	"fmt"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"

	"factura-electronica/internal/system/models"
)

func ShowPage(inv *models.Invoice, qrBase64 string) g.Node {
	return h.Div(
		h.H1(h.Class("text-2xl font-bold mb-6"), g.Text("Factura "+inv.Prefix+inv.Number)),

		h.Div(h.Class("bg-white p-6 rounded shadow-sm border space-y-6"),

			h.Div(h.Class("flex justify-center mb-4"),
				h.Img(h.Src(qrBase64), h.Width("200"), h.Height("200"), h.Alt("QR Factura")),
			),

			h.Div(h.Class("bg-gray-50 p-3 rounded text-sm font-mono break-all"),
				g.Text("CUFE: "+inv.Cufe),
			),

			h.FieldSet(
				h.Legend(h.Class("text-lg font-semibold text-gray-700"), g.Text("Emisor")),
				h.Div(h.Class("grid grid-cols-2 gap-2 text-sm"),
					infoRow("NIT", inv.IssuerNIT+"-"+inv.IssuerDV),
					infoRow("Razon Social", inv.IssuerBusinessName),
					infoRow("Direccion", inv.IssuerAddress),
					infoRow("Telefono", inv.IssuerPhone),
					infoRow("Email", inv.IssuerEmail),
				),
			),

			h.FieldSet(
				h.Legend(h.Class("text-lg font-semibold text-gray-700"), g.Text("Adquiriente")),
				h.Div(h.Class("grid grid-cols-2 gap-2 text-sm"),
					infoRow("NIT", inv.ReceiverNIT+"-"+inv.ReceiverDV),
					infoRow("Razon Social", inv.ReceiverBusinessName),
					infoRow("Direccion", inv.ReceiverAddress),
					infoRow("Telefono", inv.ReceiverPhone),
					infoRow("Email", inv.ReceiverEmail),
				),
			),

			h.FieldSet(
				h.Legend(h.Class("text-lg font-semibold text-gray-700"), g.Text("Totales")),
				h.Div(h.Class("grid grid-cols-3 gap-4"),
					totalBox("Subtotal", fmt.Sprintf("$%.2f", inv.Subtotal), "text-gray-600"),
					totalBox("IVA 19%", fmt.Sprintf("$%.2f", inv.Tax), "text-gray-600"),
					totalBox("Total", fmt.Sprintf("$%.2f", inv.Total), "text-blue-600 font-bold"),
				),
			),

			h.Div(h.Class("text-xs text-gray-400"),
				g.Text("Creado: "+inv.CreatedAt),
			),
		),

		h.Div(h.Class("flex gap-4 mt-6"),
			h.A(h.Href("/invoices/"+inv.ID+"/xml"),
				h.Class("bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700"),
				g.Text("Descargar XML"),
			),
			h.A(h.Href("/invoices/"+inv.ID+"/pdf"),
				h.Class("bg-red-600 text-white px-4 py-2 rounded hover:bg-red-700"),
				g.Text("Descargar PDF"),
			),
			h.A(h.Href("/invoices"),
				h.Class("bg-gray-200 text-gray-700 px-4 py-2 rounded hover:bg-gray-300"),
				g.Text("Volver"),
			),
		),
	)
}

func infoRow(label, value string) g.Node {
	return h.Div(
		h.Span(h.Class("font-medium text-gray-500"), g.Text(label+":")),
		h.Span(h.Class("text-gray-800"), g.Text(value)),
	)
}

func totalBox(label, value, class string) g.Node {
	return h.Div(h.Class("bg-gray-50 p-4 rounded text-center"),
		h.Div(h.Class("text-sm text-gray-500"), g.Text(label)),
		h.Div(h.Class("text-xl "+class), g.Text(value)),
	)
}
