package invoices

import (
	"net/http"

	"factura-electronica/internal/system/components"
)

func New(w http.ResponseWriter, r *http.Request) {
	components.Page("Nueva Factura - FacturaElectrónica", NewPage()).Render(w)
}
