package invoices

import (
	"net/http"

	"factura-electronica/internal/system/json"
	"factura-electronica/internal/system/services"
)

func List(w http.ResponseWriter, r *http.Request) {
	invoiceSvc := services.InvoiceFromContext(r.Context())

	invoices, err := invoiceSvc.GetAll()
	if err != nil {
		json.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	json.Write(w, http.StatusOK, invoices)
}
