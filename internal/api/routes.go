package api

import (
	invoices "factura-electronica/internal/api/invoices"

	"go.leapkit.dev/core/server"
)

func RegisterRoutes(r server.Router) {
	r.HandleFunc("GET /api/invoices", invoices.List)
	r.HandleFunc("POST /api/invoices", invoices.Create)
	r.HandleFunc("GET /api/invoices/{id}", invoices.Show)
}
