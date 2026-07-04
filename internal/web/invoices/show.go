package invoices

import (
	"net/http"

	"factura-electronica/internal/system/components"
	"factura-electronica/internal/system/services"
)

func Show(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing invoice ID", http.StatusBadRequest)
		return
	}

	invoiceSvc := services.InvoiceFromContext(r.Context())

	inv, err := invoiceSvc.GetByID(id)
	if err != nil {
		http.Error(w, "Invoice not found", http.StatusNotFound)
		return
	}

	qrSvc := services.QRFromContext(r.Context())

	qr, err := qrSvc.GenerateBase64(inv.Cufe)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	components.Page("Factura - FacturaElectrónica", ShowPage(inv, qr)).Render(w)
}
