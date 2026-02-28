-- name: GetAppSetting :one
SELECT * FROM app_setting WHERE "AppSettingKey" = $1;

-- name: UpsertAppSetting :one
INSERT INTO app_setting ("AppSettingKey", "AppSettingValue")
VALUES ($1, $2)
ON CONFLICT ("AppSettingKey")
DO UPDATE SET "AppSettingValue" = EXCLUDED."AppSettingValue"
RETURNING *;
