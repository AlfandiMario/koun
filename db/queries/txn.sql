-- name: CreateTxn :one
INSERT INTO txn ("TxnType", "TxnIsDebit", "TxnAmount", "TxnDescription", "TxnNote",
    "TxnDate", "TxnWalletID", "TxnCategoryID", "TxnTransferPairID")
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING *;

-- name: UpdateTxnPairID :exec
UPDATE txn SET "TxnTransferPairID" = $2 WHERE "TxnID" = $1;

-- name: GetTxnByID :one
SELECT t.*, c."CategoryName", c."CategoryIcon", w."WalletName"
FROM txn t
LEFT JOIN category c ON c."CategoryID" = t."TxnCategoryID"
JOIN wallet w ON w."WalletID" = t."TxnWalletID"
WHERE t."TxnID" = $1;

-- name: GetTxns :many
SELECT t.*, c."CategoryName", c."CategoryIcon", w."WalletName"
FROM txn t
LEFT JOIN category c ON c."CategoryID" = t."TxnCategoryID"
JOIN wallet w ON w."WalletID" = t."TxnWalletID"
WHERE (sqlc.narg('wallet_id')::BIGINT IS NULL OR t."TxnWalletID" = sqlc.narg('wallet_id'))
  AND (sqlc.narg('month')::TEXT IS NULL OR TO_CHAR(t."TxnDate", 'YYYY-MM') = sqlc.narg('month'))
  AND (sqlc.narg('txn_type')::TEXT IS NULL OR t."TxnType" = sqlc.narg('txn_type'))
ORDER BY t."TxnDate" DESC, t."TxnID" DESC
LIMIT $1 OFFSET $2;

-- name: GetRecentTxns :many
SELECT t.*, c."CategoryName", c."CategoryIcon", w."WalletName"
FROM txn t
LEFT JOIN category c ON c."CategoryID" = t."TxnCategoryID"
JOIN wallet w ON w."WalletID" = t."TxnWalletID"
ORDER BY t."TxnDate" DESC, t."TxnID" DESC
LIMIT $1;

-- name: UpdateTxn :one
UPDATE txn SET
    "TxnType" = $2, "TxnIsDebit" = $3, "TxnAmount" = $4, "TxnDescription" = $5,
    "TxnNote" = $6, "TxnDate" = $7, "TxnWalletID" = $8, "TxnCategoryID" = $9
WHERE "TxnID" = $1 RETURNING *;

-- name: DeleteTxn :exec
DELETE FROM txn WHERE "TxnID" = $1;

-- name: GetMonthlyTotals :one
SELECT
    COALESCE(SUM(CASE WHEN NOT "TxnIsDebit" AND "TxnType" = 'income' THEN "TxnAmount" ELSE 0 END), 0)::BIGINT AS total_income,
    COALESCE(SUM(CASE WHEN "TxnIsDebit" AND "TxnType" = 'expense' THEN "TxnAmount" ELSE 0 END), 0)::BIGINT AS total_expense
FROM txn
WHERE TO_CHAR("TxnDate", 'YYYY-MM') = @month::TEXT;

-- name: GetMonthlySummary :many
SELECT c."CategoryID", c."CategoryName", c."CategoryIcon", t."TxnType",
    SUM(t."TxnAmount")::BIGINT AS total
FROM txn t
JOIN category c ON c."CategoryID" = t."TxnCategoryID"
WHERE TO_CHAR(t."TxnDate", 'YYYY-MM') = @month::TEXT
  AND t."TxnType" IN ('income', 'expense')
GROUP BY c."CategoryID", c."CategoryName", c."CategoryIcon", t."TxnType"
ORDER BY total DESC;
