package handler

import (
	"net/http"
	"time"

	"github.com/AlfandiMario/koun/internal/service"
	"github.com/AlfandiMario/koun/views/pages"
	"go.uber.org/zap"
)

type PageHandler struct {
	authSvc     *service.AuthService
	dashSvc     *service.DashboardService
	walletSvc   *service.WalletService
	txnSvc      *service.TxnService
	categorySvc *service.CategoryService
	assetSvc    *service.AssetService
	summarySvc  *service.SummaryService
	logger      *zap.Logger
}

func NewPageHandler(
	authSvc *service.AuthService,
	dashSvc *service.DashboardService,
	walletSvc *service.WalletService,
	txnSvc *service.TxnService,
	categorySvc *service.CategoryService,
	assetSvc *service.AssetService,
	summarySvc *service.SummaryService,
	logger *zap.Logger,
) *PageHandler {
	return &PageHandler{
		authSvc:     authSvc,
		dashSvc:     dashSvc,
		walletSvc:   walletSvc,
		txnSvc:      txnSvc,
		categorySvc: categorySvc,
		assetSvc:    assetSvc,
		summarySvc:  summarySvc,
		logger:      logger,
	}
}

func (h *PageHandler) SetupPage(w http.ResponseWriter, r *http.Request) {
	if !h.authSvc.NeedsSetup(r.Context()) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	pages.SetupPage().Render(r.Context(), w)
}

func (h *PageHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	if h.authSvc.NeedsSetup(r.Context()) {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}
	pages.LoginPage(false).Render(r.Context(), w)
}

func (h *PageHandler) DashboardPage(w http.ResponseWriter, r *http.Request) {
	data, err := h.dashSvc.Get(r.Context())
	if err != nil {
		h.logger.Error("dashboard_page_error", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	pages.DashboardPage(pages.DashboardData{
		TotalBalance:   data.TotalBalance,
		Wallets:        data.Wallets,
		MonthlyIncome:  data.MonthlyIncome,
		MonthlyExpense: data.MonthlyExpense,
		MonthlyNet:     data.MonthlyNet,
		RecentTxns:     data.RecentTxns,
	}).Render(r.Context(), w)
}

func (h *PageHandler) WalletsPage(w http.ResponseWriter, r *http.Request) {
	wallets, err := h.walletSvc.List(r.Context())
	if err != nil {
		h.logger.Error("wallets_page_error", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	pages.WalletsPage(wallets).Render(r.Context(), w)
}

func (h *PageHandler) TxnNewPage(w http.ResponseWriter, r *http.Request) {
	wallets, err := h.walletSvc.List(r.Context())
	if err != nil {
		h.logger.Error("txn_new_page_error", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	categories, err := h.categorySvc.List(r.Context())
	if err != nil {
		h.logger.Error("txn_new_page_error", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	pages.TxnNewPage(pages.TxnFormData{
		Wallets:    wallets,
		Categories: categories,
	}).Render(r.Context(), w)
}

func (h *PageHandler) TransactionsPage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filterWallet := q.Get("walletId")
	filterMonth := q.Get("month")
	filterType := q.Get("type")

	var walletID *int64
	if filterWallet != "" {
		id, err := parseID(filterWallet)
		if err == nil {
			walletID = &id
		}
	}
	var month *string
	if filterMonth != "" {
		month = &filterMonth
	}
	var txnType *string
	if filterType != "" {
		txnType = &filterType
	}

	txns, err := h.txnSvc.List(r.Context(), 50, 0, walletID, month, txnType)
	if err != nil {
		h.logger.Error("transactions_page_error", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	wallets, err := h.walletSvc.List(r.Context())
	if err != nil {
		h.logger.Error("transactions_page_error", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	pages.TransactionsPage(txns, wallets, filterWallet, filterMonth, filterType).Render(r.Context(), w)
}

func (h *PageHandler) CategoriesPage(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categorySvc.List(r.Context())
	if err != nil {
		h.logger.Error("categories_page_error", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	pages.CategoriesPage(categories).Render(r.Context(), w)
}

func (h *PageHandler) AssetsPage(w http.ResponseWriter, r *http.Request) {
	data, err := h.assetSvc.GetNetWorth(r.Context())
	if err != nil {
		h.logger.Error("assets_page_error", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	pages.AssetsPage(pages.NetWorthData{
		TotalCash:   data.TotalCash,
		TotalAssets: data.TotalAssets,
		GrandTotal:  data.GrandTotal,
		Assets:      data.Assets,
	}).Render(r.Context(), w)
}

func (h *PageHandler) SummaryPage(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}

	data, err := h.summarySvc.GetMonthlySummary(r.Context(), month)
	if err != nil {
		h.logger.Error("summary_page_error", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	pages.SummaryPage(pages.SummaryData{
		Month:        data.Month,
		TotalIncome:  data.TotalIncome,
		TotalExpense: data.TotalExpense,
		Net:          data.Net,
		ByCategory:   data.ByCategory,
	}).Render(r.Context(), w)
}

func (h *PageHandler) SettingsPage(w http.ResponseWriter, r *http.Request) {
	pages.SettingsPage().Render(r.Context(), w)
}
