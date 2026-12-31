-- name: GetBranchByID :one
SELECT *
FROM branches
WHERE id = $1;

-- name: GetBranchBySlug :one
SELECT *
FROM branches
WHERE slug = $1
  AND is_active = TRUE;

-- name: ListActiveBranches :many
SELECT *
FROM branches
WHERE is_active = TRUE
ORDER BY name ASC;

-- name: CreateBranch :one
INSERT INTO branches (
    id,
    name,
    slug,
    address,
    opening_hours
)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;