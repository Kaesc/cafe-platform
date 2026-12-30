-- name: CreateStaffMembership :one
INSERT INTO staff_memberships (
    id,
    branch_id,
    staff_user_id,
    role
)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListActiveStaffMemberships :many
SELECT
    sm.id,
    sm.branch_id,
    sm.staff_user_id,
    sm.role,
    b.name AS branch_name
FROM staff_memberships sm
JOIN branches b ON b.id = sm.branch_id
JOIN staff_users su ON su.id = sm.staff_user_id
WHERE sm.staff_user_id = $1
  AND sm.is_active = TRUE
  AND b.is_active = TRUE
  AND su.is_active = TRUE
ORDER BY b.name ASC;