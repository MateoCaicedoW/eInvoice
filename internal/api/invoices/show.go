package invoices

import (
	"net/http"

	"factura-electronica/internal/system/json"
	"factura-electronica/internal/system/services"
)

func Show(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		json.Error(w, http.StatusBadRequest, "Missing invoice ID")
		return
	}

	invoiceSvc := services.InvoiceFromContext(r.Context())

	inv, err := invoiceSvc.GetByID(id)
	if err != nil {
		json.Error(w, http.StatusNotFound, "Invoice not found")
		return
	}

	json.Write(w, http.StatusOK, inv)
}
