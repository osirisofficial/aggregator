-- name: AddFeed :one
INSERT INTO feeds(name,url,user_id)
VALUES(
       $1,
       $2,
       $3
      )
RETURNING *;

-- name: Feeds :many
SELECT *
FROM feeds;