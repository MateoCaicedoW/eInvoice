package invoices

import (
	"fmt"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"

	"factura-electronica/internal/system/models"
)

func ListPage(invoices []models.Invoice) g.Node {
	return h.Div(
		h.H1(h.Class("text-2xl font-bold mb-6"), g.Text("Facturas")),
		h.A(h.Href("/invoices/new"),
			h.Class("inline-block bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 mb-6"),
			g.Text("+ Nueva Factura"),
		),
		h.Table(h.Class("min-w-full bg-white border border-gray-200 rounded"),
			h.THead(
				h.Tr(
					h.Th(h.Class("px-4 py-2 border-b text-left text-sm font-medium text-gray-600"), g.Text("Numero")),
					h.Th(h.Class("px-4 py-2 border-b text-left text-sm font-medium text-gray-600"), g.Text("Adquiriente")),
					h.Th(h.Class("px-4 py-2 border-b text-left text-sm font-medium text-gray-600"), g.Text("Fecha")),
					h.Th(h.Class("px-4 py-2 border-b text-left text-sm font-medium text-gray-600"), g.Text("Total")),
					h.Th(h.Class("px-4 py-2 border-b text-left text-sm font-medium text-gray-600"), g.Text("CUFE")),
					h.Th(h.Class("px-4 py-2 border-b text-left text-sm font-medium text-gray-600"), g.Text("Acciones")),
				),
			),
			h.TBody(
				g.Map(invoices, func(inv models.Invoice) g.Node {
					return h.Tr(
						h.Td(h.Class("px-4 py-2 border-b text-sm"), g.Text(inv.Prefix+inv.Number)),
						h.Td(h.Class("px-4 py-2 border-b text-sm"), g.Text(inv.ReceiverBusinessName)),
						h.Td(h.Class("px-4 py-2 border-b text-sm"), g.Text(inv.IssueDate)),
						h.Td(h.Class("px-4 py-2 border-b text-sm font-medium"), g.Text(fmt.Sprintf("$%.2f", inv.Total))),
						h.Td(h.Class("px-4 py-2 border-b text-sm text-gray-500"), g.Text(truncate(inv.Cufe, 12))),
						h.Td(h.Class("px-4 py-2 border-b text-sm"),
							h.A(h.Href("/invoices/"+inv.ID), h.Class("text-blue-600 hover:text-blue-800 mr-2"), g.Text("Ver")),
							h.A(h.Href("/invoices/"+inv.ID+"/xml"), h.Class("text-green-600 hover:text-green-800 mr-2"), g.Text("XML")),
							h.A(h.Href("/invoices/"+inv.ID+"/pdf"), h.Class("text-red-600 hover:text-red-800"), g.Text("PDF")),
						),
					)
				})...,
			),
		),
	)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
