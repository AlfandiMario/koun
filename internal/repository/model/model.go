package model

import "time"

type Wallet struct {
	ID             int64
	Name           string
	Color          string
	Icon           string
	InitialBalance int64
	Order          int32
	IsArchived     bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type WalletWithBalance struct {
	Wallet
	Balance int64
}

type Category struct {
	ID        int64
	Name      string
	Type      string // "income" | "expense"
	Icon      string
	Order     int32
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Txn struct {
	ID             int64
	Type           string // "income" | "expense" | "transfer"
	IsDebit        bool
	Amount         int64
	Description    string
	Note           string
	Date           time.Time
	WalletID       int64
	CategoryID     *int64
	TransferPairID *int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type TxnRow struct {
	Txn
	CategoryName string
	CategoryIcon string
	WalletName   string
}

type Asset struct {
	ID        int64
	Name      string
	Icon      string
	Value     int64
	Order     int32
	CreatedAt time.Time
	UpdatedAt time.Time
}

type AppSetting struct {
	ID        int64
	Key       string
	Value     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CategorySummary struct {
	CategoryID   int64
	CategoryName string
	CategoryIcon string
	Type         string
	Total        int64
}
