-- name: CreateStaffSession :one
INSERT INTO staff_sessions (
    id,
    staff_user_id,
    token_hash,
    expires_at
)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetActiveStaffSession :one
SELECT s.*
FROM staff_sessions s
JOIN staff_users u ON u.id = s.staff_user_id
WHERE s.token_hash = $1
  AND s.revoked_at IS NULL
  AND s.expires_at > NOW()
  AND u.is_active = TRUE;

-- name: RevokeStaffSession :exec
UPDATE staff_sessions
SET revoked_at = NOW()
WHERE id = $1
  AND revoked_at IS NULL;

-- name: RevokeAllStaffSessions :exec
UPDATE staff_sessions
SET revoked_at = NOW()
WHERE staff_user_id = $1
  AND revoked_at IS NULL;