-- name: ListMaterialPricesByMaterialIDAndRegion :many
SELECT * FROM material_prices
WHERE material_id = $1 AND ($2 = '' OR region = $2)
ORDER BY effective_from DESC;

-- name: ListServices :many
SELECT * FROM services;
