package services

import (
	"context"
	"net/http"
)

type ctxKey string

const (
	keyInvoice ctxKey = "invoice"
	keyDIAN    ctxKey = "dian"
	keyPDF     ctxKey = "pdf"
	keyQR      ctxKey = "qr"
)

func InvoiceFromContext(ctx context.Context) InvoiceService {
	return ctx.Value(keyInvoice).(InvoiceService)
}

func DIANFromContext(ctx context.Context) DIANService {
	return ctx.Value(keyDIAN).(DIANService)
}

func PDFFromContext(ctx context.Context) PDFService {
	return ctx.Value(keyPDF).(PDFService)
}

func QRFromContext(ctx context.Context) QRService {
	return ctx.Value(keyQR).(QRService)
}

func WithServices(invoice InvoiceService, dian DIANService, pdf PDFService, qr QRService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			ctx = context.WithValue(ctx, keyInvoice, invoice)
			ctx = context.WithValue(ctx, keyDIAN, dian)
			ctx = context.WithValue(ctx, keyPDF, pdf)
			ctx = context.WithValue(ctx, keyQR, qr)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
