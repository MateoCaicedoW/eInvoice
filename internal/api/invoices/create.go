package invoices

import (
	"encoding/json"
	"fmt"
	"net/http"

	"factura-electronica/internal/system/models"
	"factura-electronica/internal/system/services"

	j "factura-electronica/internal/system/json"
)

func Create(w http.ResponseWriter, r *http.Request) {
	var input models.InvoiceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		j.Error(w, http.StatusBadRequest, fmt.Sprintf("Invalid JSON: %s", err))
		return
	}

	if input.Number == "" || input.IssuerNIT == "" || input.ReceiverNIT == "" {
		j.Error(w, http.StatusBadRequest, "Missing required fields: number, issuer_nit, receiver_nit")
		return
	}

	if input.IssueDate == "" {
		input.IssueDate = "2026-06-29T10:00:00"
	}
	if input.DocumentType == "" {
		input.DocumentType = "01"
	}

	dianSvc := services.DIANFromContext(r.Context())
	invoiceSvc := services.InvoiceFromContext(r.Context())

	cufe := dianSvc.GenerateCUFE(input)

	xmlContent, err := dianSvc.GenerateXML(input, cufe)
	if err != nil {
		j.Error(w, http.StatusInternalServerError, fmt.Sprintf("Error generating XML: %s", err))
		return
	}

	itemsJSON, _ := json.Marshal(input.Items)

	inv := &models.Invoice{
		Number:          input.Number,
		Prefix:         input.Prefix,
		IssueDate:      input.IssueDate,
		DocumentType:   input.DocumentType,

		IssuerNIT:          input.IssuerNIT,
		IssuerDV:           input.IssuerDV,
		IssuerBusinessName: input.IssuerBusinessName,
		IssuerAddress:      input.IssuerAddress,
		IssuerPhone:        input.IssuerPhone,
		IssuerEmail:        input.IssuerEmail,

		ReceiverNIT:          input.ReceiverNIT,
		ReceiverDV:           input.ReceiverDV,
		ReceiverBusinessName: input.ReceiverBusinessName,
		ReceiverAddress:      input.ReceiverAddress,
		ReceiverPhone:        input.ReceiverPhone,
		ReceiverEmail:        input.ReceiverEmail,

		Subtotal:   input.Subtotal,
		Tax:        input.Tax,
		Total:      input.Total,
		ItemsJSON:  string(itemsJSON),
		Cufe:       cufe,
		XMLContent: xmlContent,
	}

	if err := invoiceSvc.Create(inv); err != nil {
		j.Error(w, http.StatusInternalServerError, fmt.Sprintf("Error saving invoice: %s", err))
		return
	}

	w.Header().Set("Location", "/api/invoices/"+inv.ID)
	j.Write(w, http.StatusCreated, inv)
}
