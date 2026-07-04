package invoices

import (
	"fmt"
	"net/http"

	"factura-electronica/internal/system/services"
)

func DownloadXML(w http.ResponseWriter, r *http.Request) {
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

	filename := fmt.Sprintf("factura_%s%s.xml", inv.Prefix, inv.Number)
	w.Header().Set("Content-Type", "application/xml")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Write([]byte(inv.XMLContent))
}
