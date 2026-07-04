package invoices

import (
	"net/http"

	"factura-electronica/internal/system/components"
	"factura-electronica/internal/system/services"
)

func List(w http.ResponseWriter, r *http.Request) {
	invoiceSvc := services.InvoiceFromContext(r.Context())

	invoices, err := invoiceSvc.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	components.Page("Facturas - FacturaElectrónica", ListPage(invoices)).Render(w)
}
