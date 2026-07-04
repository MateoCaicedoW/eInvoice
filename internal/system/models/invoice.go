package models

type LineItem struct {
	Description string  `json:"description"`
	Quantity    int     `json:"quantity"`
	UnitValue   float64 `json:"unit_value"`
	Total       float64 `json:"total"`
}

type Invoice struct {
	ID                string  `json:"id"`
	Number            string  `json:"number"`
	Prefix            string  `json:"prefix"`
	IssueDate         string  `json:"issue_date"`
	DocumentType      string  `json:"document_type"`

	IssuerNIT          string `json:"issuer_nit"`
	IssuerDV           string `json:"issuer_dv"`
	IssuerBusinessName string `json:"issuer_business_name"`
	IssuerAddress      string `json:"issuer_address"`
	IssuerPhone        string `json:"issuer_phone"`
	IssuerEmail        string `json:"issuer_email"`

	ReceiverNIT          string `json:"receiver_nit"`
	ReceiverDV           string `json:"receiver_dv"`
	ReceiverBusinessName string `json:"receiver_business_name"`
	ReceiverAddress      string `json:"receiver_address"`
	ReceiverPhone        string `json:"receiver_phone"`
	ReceiverEmail        string `json:"receiver_email"`

	Subtotal   float64 `json:"subtotal"`
	Tax        float64 `json:"tax"`
	Total      float64 `json:"total"`

	ItemsJSON  string `json:"items_json"`
	Cufe       string `json:"cufe"`
	XMLContent string `json:"xml_content"`
	CreatedAt  string `json:"created_at"`
}

type InvoiceInput struct {
	Number       string `json:"number"`
	Prefix      string `json:"prefix"`
	IssueDate   string `json:"issue_date"`
	DocumentType string `json:"document_type"`

	IssuerNIT          string `json:"issuer_nit"`
	IssuerDV           string `json:"issuer_dv"`
	IssuerBusinessName string `json:"issuer_business_name"`
	IssuerAddress      string `json:"issuer_address"`
	IssuerPhone        string `json:"issuer_phone"`
	IssuerEmail        string `json:"issuer_email"`

	ReceiverNIT          string `json:"receiver_nit"`
	ReceiverDV           string `json:"receiver_dv"`
	ReceiverBusinessName string `json:"receiver_business_name"`
	ReceiverAddress      string `json:"receiver_address"`
	ReceiverPhone        string `json:"receiver_phone"`
	ReceiverEmail        string `json:"receiver_email"`

	Subtotal float64      `json:"subtotal"`
	Tax      float64      `json:"tax"`
	Total    float64      `json:"total"`
	Items    []ItemInput `json:"items"`
}

type ItemInput struct {
	Description string  `json:"description"`
	Quantity    int     `json:"quantity"`
	UnitValue   float64 `json:"unit_value"`
}
