-- name: CreateStaffUser :one
INSERT INTO staff_users (
    id,
    email,
    display_name,
    password_hash
)
VALUES ($1, $2, $3, $4)
RETURNING id, email, display_name,
          is_active, created_at, updated_at;

-- name: GetStaffByEmail :one
SELECT *
FROM staff_users
WHERE email = $1
  AND is_active = TRUE;

-- name: GetStaffByID :one
SELECT id, email, display_name,
       is_active, created_at, updated_at
FROM staff_users
WHERE id = $1;