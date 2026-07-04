package web

import (
	invoices "factura-electronica/internal/web/invoices"

	"go.leapkit.dev/core/server"
)

func RegisterRoutes(r server.Router) {
	r.HandleFunc("GET /{$}", invoices.Index)
	r.HandleFunc("GET /invoices", invoices.List)
	r.HandleFunc("GET /invoices/new", invoices.New)
	r.HandleFunc("POST /invoices", invoices.Create)
	r.HandleFunc("GET /invoices/{id}", invoices.Show)
	r.HandleFunc("GET /invoices/{id}/xml", invoices.DownloadXML)
	r.HandleFunc("GET /invoices/{id}/pdf", invoices.DownloadPDF)
}
