-- name: GetAssets :many
SELECT * FROM asset ORDER BY "AssetOrder";

-- name: CreateAsset :one
INSERT INTO asset ("AssetName", "AssetIcon", "AssetValue", "AssetOrder")
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateAsset :one
UPDATE asset SET "AssetName" = $2, "AssetIcon" = $3, "AssetValue" = $4
WHERE "AssetID" = $1 RETURNING *;

-- name: DeleteAsset :exec
DELETE FROM asset WHERE "AssetID" = $1;

-- name: GetTotalAssetValue :one
SELECT COALESCE(SUM("AssetValue"), 0)::BIGINT AS total FROM asset;
