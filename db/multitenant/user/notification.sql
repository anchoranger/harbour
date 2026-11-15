CREATE TABLE notifications
(
    id         bigserial PRIMARY KEY,
    title      text        NOT NULL,
    content    text        NOT NULL,
    created_by bigint      NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE notification_dispatches
(
    notification_id bigint      NOT NULL REFERENCES notifications (id),
    user_id         bigint      NOT NULL REFERENCES users (id),
    is_important    boolean     NOT NULL DEFAULT FALSE,
    sent_at         timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    read_at         timestamptz,
    PRIMARY KEY (notification_id, user_id)
);

-- Total notifications dispatched to the authenticated user.
-- name: CountMyNotifications :one
SELECT COUNT(*)::bigint
FROM notification_dispatches d
         JOIN notifications n ON n.id = d.notification_id
WHERE d.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(read_filter)::boolean IS NULL OR
       (d.read_at IS NOT NULL) = sqlc.narg(read_filter)::boolean)
  AND (sqlc.narg(important_filter)::boolean IS NULL OR
       d.is_important = sqlc.narg(important_filter)::boolean);

-- Notifications dispatched to the authenticated user.
-- name: ListMyNotifications :many
SELECT n.id,
       n.title,
       n.content,
       n.created_by,
       creator.username AS created_by_username,
       n.created_at,
       d.is_important,
       d.sent_at,
       d.read_at
FROM notification_dispatches d
         JOIN notifications n ON n.id = d.notification_id
         JOIN users creator ON creator.id = n.created_by
WHERE d.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(read_filter)::boolean IS NULL OR
       (d.read_at IS NOT NULL) = sqlc.narg(read_filter)::boolean)
  AND (sqlc.narg(important_filter)::boolean IS NULL OR
       d.is_important = sqlc.narg(important_filter)::boolean)
ORDER BY d.sent_at DESC, n.id DESC
LIMIT sqlc.arg(result_limit)::integer
OFFSET sqlc.arg(result_offset)::bigint;

-- Marks a dispatch belonging to the authenticated user as read. Repeated calls
-- preserve the original read time.
-- name: MarkNotificationRead :one
UPDATE notification_dispatches
SET read_at = COALESCE(read_at, CURRENT_TIMESTAMP)
WHERE notification_id = sqlc.arg(notification_id)
  AND user_id = sqlc.arg(user_id)
RETURNING notification_id;

-- Total notifications matching the administrator filters.
-- name: CountNotifications :one
SELECT COUNT(*)::bigint
FROM notifications n
         JOIN users creator ON creator.id = n.created_by
WHERE (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', n.title, n.content, creator.username)
           ILIKE '%' || sqlc.arg(search_query)::text || '%')
  AND (COALESCE(cardinality(sqlc.arg(created_by_user_ids)::bigint[]), 0) = 0 OR
       n.created_by = ANY (sqlc.arg(created_by_user_ids)::bigint[]));

-- Administrator notification list with recipient/read totals.
-- name: ListNotifications :many
SELECT n.id,
       n.title,
       n.content,
       n.created_by,
       creator.username AS created_by_username,
       n.created_at,
       COUNT(d.user_id)::bigint AS recipient_count,
       COUNT(d.read_at)::bigint AS read_count
FROM notifications n
         JOIN users creator ON creator.id = n.created_by
         LEFT JOIN notification_dispatches d ON d.notification_id = n.id
WHERE (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', n.title, n.content, creator.username)
           ILIKE '%' || sqlc.arg(search_query)::text || '%')
  AND (COALESCE(cardinality(sqlc.arg(created_by_user_ids)::bigint[]), 0) = 0 OR
       n.created_by = ANY (sqlc.arg(created_by_user_ids)::bigint[]))
GROUP BY n.id, creator.username
ORDER BY n.created_at DESC, n.id DESC
LIMIT sqlc.arg(result_limit)::integer
OFFSET sqlc.arg(result_offset)::bigint;

-- name: GetNotificationSummary :one
SELECT n.id,
       n.title,
       n.content,
       n.created_by,
       creator.username AS created_by_username,
       n.created_at
FROM notifications n
         JOIN users creator ON creator.id = n.created_by
WHERE n.id = $1;

-- name: ListNotificationDispatches :many
SELECT d.user_id,
       recipient.username,
       d.is_important,
       d.sent_at,
       d.read_at
FROM notification_dispatches d
         JOIN users recipient ON recipient.id = d.user_id
WHERE d.notification_id = $1
ORDER BY d.sent_at DESC, d.user_id;

-- name: CountExistingUsers :one
SELECT COUNT(*)::bigint
FROM users
WHERE id = ANY (sqlc.arg(user_ids)::bigint[]);

-- Roles shown in the administrator's responsibility-based recipient selector.
-- name: ListNotificationRecipientRoles :many
SELECT r.id,
       r.name,
       COUNT(ur.user_id)::bigint AS user_count
FROM roles r
         LEFT JOIN user_roles ur ON ur.role_id = r.id
GROUP BY r.id
ORDER BY r.name, r.id;

-- name: NotificationRecipientRoleExists :one
SELECT EXISTS(
           SELECT 1
           FROM roles
           WHERE id = sqlc.arg(role_id)
       );

-- name: ListNotificationUserIDsByRole :many
SELECT user_id
FROM user_roles
WHERE role_id = sqlc.arg(role_id)
ORDER BY user_id;

-- name: ListAllNotificationUserIDs :many
SELECT id
FROM users
ORDER BY id;

-- Users who can administrate the tenant. CREATE_USER is currently the shared
-- administrator policy; the role-name fallback supports existing tenant data.
-- name: ListAdministratorUserIDs :many
SELECT DISTINCT ur.user_id
FROM user_roles ur
         JOIN roles r ON r.id = ur.role_id
         LEFT JOIN roles_policies rp ON rp.role_id = r.id
WHERE (rp.resource = 'CREATE_USER' AND rp.action = 'allow')
   OR lower(r.name) = 'admin'
   OR lower(r.name) LIKE '%administrator%'
ORDER BY ur.user_id;

-- name: CountExistingNotificationRecipients :one
SELECT COUNT(*)::bigint
FROM notification_dispatches
WHERE notification_id = sqlc.arg(notification_id)
  AND user_id = ANY (sqlc.arg(user_ids)::bigint[]);

-- name: CreateNotification :one
INSERT INTO notifications (title, content, created_by)
VALUES (sqlc.arg(title), sqlc.arg(content), sqlc.arg(created_by))
RETURNING id;

-- name: CreateNotificationDispatch :exec
INSERT INTO notification_dispatches (notification_id, user_id, is_important)
VALUES (sqlc.arg(notification_id), sqlc.arg(user_id), sqlc.arg(is_important))
ON CONFLICT (notification_id, user_id) DO NOTHING;
