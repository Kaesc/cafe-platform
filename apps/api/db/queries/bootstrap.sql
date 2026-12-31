-- name: HasStaffUsers :one
SELECT EXISTS (
    SELECT 1
    FROM staff_users
);