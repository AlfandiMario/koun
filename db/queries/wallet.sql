-- name: CreateWallet :one
INSERT INTO wallet ("WalletName", "WalletColor", "WalletIcon", "WalletInitialBalance", "WalletOrder")
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetWalletsWithBalance :many
SELECT w.*,
    (w."WalletInitialBalance" + COALESCE(SUM(
        CASE WHEN t."TxnIsDebit" THEN -t."TxnAmount" ELSE t."TxnAmount" END
    ), 0))::BIGINT AS balance
FROM wallet w
LEFT JOIN txn t ON t."TxnWalletID" = w."WalletID"
WHERE w."WalletIsArchived" = FALSE
GROUP BY w."WalletID"
ORDER BY w."WalletOrder";

-- name: GetTotalBalance :one
SELECT COALESCE(SUM(balance), 0)::BIGINT AS total_balance
FROM (
    SELECT w."WalletInitialBalance" + COALESCE(SUM(
        CASE WHEN t."TxnIsDebit" THEN -t."TxnAmount" ELSE t."TxnAmount" END
    ), 0) AS balance
    FROM wallet w
    LEFT JOIN txn t ON t."TxnWalletID" = w."WalletID"
    WHERE w."WalletIsArchived" = FALSE
    GROUP BY w."WalletID"
) sub;

-- name: UpdateWallet :one
UPDATE wallet SET
    "WalletName" = $2, "WalletColor" = $3, "WalletIcon" = $4,
    "WalletInitialBalance" = $5, "WalletOrder" = $6
WHERE "WalletID" = $1 RETURNING *;

-- name: ArchiveWallet :exec
UPDATE wallet SET "WalletIsArchived" = TRUE WHERE "WalletID" = $1;
