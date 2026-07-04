package internal

import (
	"cmp"
	"database/sql"
	"net/http"
	"os"

	"factura-electronica/internal/api"
	"factura-electronica/internal/system/assets"
	"factura-electronica/internal/system/services"
	"factura-electronica/internal/web"

	"go.leapkit.dev/core/server"

	_ "modernc.org/sqlite"
)

var (
	DBFn = func() (*sql.DB, error) {
		return sql.Open("sqlite", cmp.Or(os.Getenv("DATABASE_URL"), "database.db"))
	}

	host          = cmp.Or(os.Getenv("HOST"), "0.0.0.0")
	port          = cmp.Or(os.Getenv("PORT"), "3000")
	sessionSecret = cmp.Or(os.Getenv("SESSION_SECRET"), "d720c059-9664-4980-8169-1158e167ae57")
	sessionName   = cmp.Or(os.Getenv("SESSION_NAME"), "leapkit_session")
)

func New() (http.Handler, string) {
	conn, err := DBFn()
	if err != nil {
		panic(err)
	}

	r := server.New(
		server.WithHost(host),
		server.WithPort(port),
		server.WithSession(sessionSecret, sessionName),
	)

	invoiceSvc := services.NewInvoiceService(conn)
	dianSvc := services.NewDIANService()
	pdfSvc := services.NewPDFService()
	qrSvc := services.NewQRService()

	r.Use(services.WithServices(invoiceSvc, dianSvc, pdfSvc, qrSvc))

	web.RegisterRoutes(r)
	api.RegisterRoutes(r)

	r.Folder("/public", assets.Manager)
	return r.Handler(), r.Addr()
}
