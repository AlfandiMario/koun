package routes

import (
	"io/fs"
	"net/http"

	"github.com/AlfandiMario/koun/internal/handler"
	"github.com/AlfandiMario/koun/internal/middleware"
	"github.com/AlfandiMario/koun/internal/service"
)

func Setup(
	mux *http.ServeMux,
	staticFS fs.FS,
	authSvc *service.AuthService,
	pageH *handler.PageHandler,
	authH *handler.AuthHandler,
	dashH *handler.DashboardHandler,
	walletH *handler.WalletHandler,
	txnH *handler.TxnHandler,
	categoryH *handler.CategoryHandler,
	assetH *handler.AssetHandler,
	summaryH *handler.SummaryHandler,
) {
	authMW := middleware.Auth(authSvc)
	apiMW := middleware.AuthAPI(authSvc)

	// Static files
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticFS)))
	mux.Handle("GET /manifest.json", serveFile(staticFS, "manifest.json"))
	mux.Handle("GET /sw.js", serveFile(staticFS, "sw.js"))

	// Auth API (no auth required)
	mux.HandleFunc("GET /api/auth/check", authH.NeedsSetup)
	mux.HandleFunc("POST /api/setup", authH.Setup)
	mux.HandleFunc("POST /api/login", authH.Login)
	mux.HandleFunc("POST /api/logout", authH.Logout)

	// API routes (auth required)
	mux.Handle("GET /api/dashboard", apiMW(http.HandlerFunc(dashH.GetDashboard)))

	mux.Handle("GET /api/wallets", apiMW(http.HandlerFunc(walletH.List)))
	mux.Handle("POST /api/wallets", apiMW(http.HandlerFunc(walletH.Create)))
	mux.Handle("PUT /api/wallets/{id}", apiMW(http.HandlerFunc(walletH.Update)))
	mux.Handle("DELETE /api/wallets/{id}", apiMW(http.HandlerFunc(walletH.Archive)))

	mux.Handle("GET /api/txns", apiMW(http.HandlerFunc(txnH.List)))
	mux.Handle("POST /api/txns", apiMW(http.HandlerFunc(txnH.Create)))
	mux.Handle("POST /api/txns/transfer", apiMW(http.HandlerFunc(txnH.CreateTransfer)))
	mux.Handle("PUT /api/txns/{id}", apiMW(http.HandlerFunc(txnH.Update)))
	mux.Handle("DELETE /api/txns/{id}", apiMW(http.HandlerFunc(txnH.Delete)))

	mux.Handle("GET /api/categories", apiMW(http.HandlerFunc(categoryH.List)))
	mux.Handle("POST /api/categories", apiMW(http.HandlerFunc(categoryH.Create)))
	mux.Handle("PUT /api/categories/{id}", apiMW(http.HandlerFunc(categoryH.Update)))
	mux.Handle("DELETE /api/categories/{id}", apiMW(http.HandlerFunc(categoryH.Delete)))

	mux.Handle("GET /api/summary", apiMW(http.HandlerFunc(summaryH.GetMonthlySummary)))

	mux.Handle("GET /api/assets", apiMW(http.HandlerFunc(assetH.List)))
	mux.Handle("POST /api/assets", apiMW(http.HandlerFunc(assetH.Create)))
	mux.Handle("PUT /api/assets/{id}", apiMW(http.HandlerFunc(assetH.Update)))
	mux.Handle("DELETE /api/assets/{id}", apiMW(http.HandlerFunc(assetH.Delete)))
	mux.Handle("GET /api/net-worth", apiMW(http.HandlerFunc(assetH.GetNetWorth)))

	// Page routes — templ SSR
	mux.HandleFunc("GET /login", pageH.LoginPage)
	mux.HandleFunc("GET /setup", pageH.SetupPage)
	mux.Handle("GET /{$}", authMW(http.HandlerFunc(pageH.DashboardPage)))
	mux.Handle("GET /transactions/new", authMW(http.HandlerFunc(pageH.TxnNewPage)))
	mux.Handle("GET /transactions", authMW(http.HandlerFunc(pageH.TransactionsPage)))
	mux.Handle("GET /summary", authMW(http.HandlerFunc(pageH.SummaryPage)))
	mux.Handle("GET /wallets", authMW(http.HandlerFunc(pageH.WalletsPage)))
	mux.Handle("GET /categories", authMW(http.HandlerFunc(pageH.CategoriesPage)))
	mux.Handle("GET /assets", authMW(http.HandlerFunc(pageH.AssetsPage)))
	mux.Handle("GET /settings", authMW(http.HandlerFunc(pageH.SettingsPage)))
}

func serveFile(fsys fs.FS, name string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Write(data)
	})
}
