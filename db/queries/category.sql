-- name: GetCategories :many
SELECT * FROM category ORDER BY "CategoryType", "CategoryOrder";

-- name: GetCategoriesByType :many
SELECT * FROM category WHERE "CategoryType" = $1 ORDER BY "CategoryOrder";

-- name: CreateCategory :one
INSERT INTO category ("CategoryName", "CategoryType", "CategoryIcon", "CategoryOrder")
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateCategory :one
UPDATE category SET "CategoryName" = $2, "CategoryIcon" = $3, "CategoryOrder" = $4
WHERE "CategoryID" = $1 RETURNING *;

-- name: DeleteCategory :exec
DELETE FROM category WHERE "CategoryID" = $1;

-- name: CountTxnsByCategory :one
SELECT COUNT(*) FROM txn WHERE "TxnCategoryID" = $1;
