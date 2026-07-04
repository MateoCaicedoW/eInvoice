package invoices

import (
	"fmt"
	"net/http"
	"strconv"

	"factura-electronica/internal/system/models"
	"factura-electronica/internal/system/services"
)

func DownloadPDF(w http.ResponseWriter, r *http.Request) {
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

	subtotal, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", inv.Subtotal), 64)
	tax, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", inv.Tax), 64)
	total, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", inv.Total), 64)

	input := models.InvoiceInput{
		Number:       inv.Number,
		Prefix:      inv.Prefix,
		IssueDate:   inv.IssueDate,
		DocumentType: inv.DocumentType,

		IssuerNIT:          inv.IssuerNIT,
		IssuerDV:           inv.IssuerDV,
		IssuerBusinessName: inv.IssuerBusinessName,
		IssuerAddress:      inv.IssuerAddress,
		IssuerPhone:        inv.IssuerPhone,
		IssuerEmail:        inv.IssuerEmail,

		ReceiverNIT:          inv.ReceiverNIT,
		ReceiverDV:           inv.ReceiverDV,
		ReceiverBusinessName: inv.ReceiverBusinessName,
		ReceiverAddress:      inv.ReceiverAddress,
		ReceiverPhone:        inv.ReceiverPhone,
		ReceiverEmail:        inv.ReceiverEmail,

		Subtotal: subtotal,
		Tax:      tax,
		Total:    total,
	}

	pdfSvc := services.PDFFromContext(r.Context())

	pdfBytes, err := pdfSvc.Generate(input, inv.Cufe)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating PDF: %s", err), http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("factura_%s%s.pdf", inv.Prefix, inv.Number)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Write(pdfBytes)
}
