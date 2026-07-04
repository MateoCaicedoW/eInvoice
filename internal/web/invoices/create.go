package invoices

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"factura-electronica/internal/system/models"
	"factura-electronica/internal/system/services"
)

func Create(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	subtotal, _ := strconv.ParseFloat(r.FormValue("subtotal"), 64)
	tax, _ := strconv.ParseFloat(r.FormValue("tax"), 64)
	total, _ := strconv.ParseFloat(r.FormValue("total"), 64)

	items := parseItems(r)

	input := models.InvoiceInput{
		Number:       r.FormValue("number"),
		Prefix:      r.FormValue("prefix"),
		IssueDate:   r.FormValue("issue_date"),
		DocumentType: "01",

		IssuerNIT:          r.FormValue("issuer_nit"),
		IssuerDV:           r.FormValue("issuer_dv"),
		IssuerBusinessName: r.FormValue("issuer_business_name"),
		IssuerAddress:      r.FormValue("issuer_address"),
		IssuerPhone:        r.FormValue("issuer_phone"),
		IssuerEmail:        r.FormValue("issuer_email"),

		ReceiverNIT:          r.FormValue("receiver_nit"),
		ReceiverDV:           r.FormValue("receiver_dv"),
		ReceiverBusinessName: r.FormValue("receiver_business_name"),
		ReceiverAddress:      r.FormValue("receiver_address"),
		ReceiverPhone:        r.FormValue("receiver_phone"),
		ReceiverEmail:        r.FormValue("receiver_email"),

		Subtotal: subtotal,
		Tax:      tax,
		Total:    total,
		Items:    items,
	}

	dianSvc := services.DIANFromContext(r.Context())
	invoiceSvc := services.InvoiceFromContext(r.Context())

	cufe := dianSvc.GenerateCUFE(input)

	xmlContent, err := dianSvc.GenerateXML(input, cufe)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating XML: %s", err), http.StatusInternalServerError)
		return
	}

	itemsJSON, _ := json.Marshal(items)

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

		Subtotal:   subtotal,
		Tax:        tax,
		Total:      total,
		ItemsJSON:  string(itemsJSON),
		Cufe:       cufe,
		XMLContent: xmlContent,
	}

	err = invoiceSvc.Create(inv)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error saving invoice: %s", err), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/invoices/"+inv.ID, http.StatusSeeOther)
}

func parseItems(r *http.Request) []models.ItemInput {
	var items []models.ItemInput
	i := 0
	for {
		desc := r.FormValue(fmt.Sprintf("items[%d].description", i))
		if desc == "" {
			break
		}
		qty, _ := strconv.Atoi(r.FormValue(fmt.Sprintf("items[%d].quantity", i)))
		val, _ := strconv.ParseFloat(r.FormValue(fmt.Sprintf("items[%d].unit_value", i)), 64)

		items = append(items, models.ItemInput{
			Description: desc,
			Quantity:    qty,
			UnitValue:   val,
		})
		i++
	}
	return items
}
