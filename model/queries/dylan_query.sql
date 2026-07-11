--
-- QUERY
--

-- name: GetPerformer :one
SELECT sqlc.embed(p)
FROM Performers p
WHERE p.slug = ?
LIMIT 1
;

-- name: GetPerformerById :one
SELECT sqlc.embed(p)
FROM Performers p
WHERE p.id = ?
LIMIT 1
;

-- name: GetFile :one
SELECT sqlc.embed(f)
FROM Files f
WHERE f.id = ?
LIMIT 1
;

-- name: GetMedia :one
SELECT sqlc.embed(m)
FROM Media m
WHERE m.id = ?
LIMIT 1
;

--
-- VIEWS
--

-- name: GetPerformerMedia :many
SELECT sqlc.embed(p), sqlc.embed(m)
FROM Performs s
LEFT JOIN Media m ON s.media_id = m.id
LEFT JOIN Performers p ON s.performer_id = p.id
WHERE p.slug = ?
ORDER BY p.slug, m.title
;

-- name: GetPerformerMediaFiles :many
SELECT sqlc.embed(p), sqlc.embed(m), sqlc.embed(f)
FROM Performs s
LEFT JOIN Media m ON s.media_id = m.id
LEFT JOIN Performers p ON s.performer_id = p.id
LEFT JOIN Files f ON m.file_id = f.id
WHERE p.slug = ?
ORDER BY p.slug, m.title
;

-- name: GetPeformerMediaCounts :one
SELECT p.slug, count(*) as "count"
FROM Performs s
LEFT JOIN Media m ON s.media_id = m.id
LEFT JOIN Performers p ON s.performer_id = p.id
WHERE p.slug = ?
GROUP BY p.slug
ORDER BY count DESC
;

-- name: GetMediaFiles :many
SELECT sqlc.embed(m)
FROM Media m
LEFT JOIN Files f ON f.id = m.file_id
WHERE m.id = ?
;

--- RANDOM Lists

-- name: GetRandomMediaByPerformers :many
SELECT *
FROM Performs s
LEFT JOIN Performers p ON p.id = s.performer_id
LEFT JOIN Media m ON m.id = s.media_id
LEFT JOIN Files f ON f.id = m.file_id
ORDER BY RANDOM()
LIMIT sqlc.arg('max')
;

-- name: GetRandomMedia :many
SELECT sqlc.embed(m), sqlc.embed(f)
FROM Media m
LEFT JOIN Files f ON f.id = m.file_id
ORDER BY RANDOM()
LIMIT sqlc.arg('max')
;

-- name: GetRandomMediaByGenres :many
SELECT *
FROM Genres
ORDER BY RANDOM()
LIMIT sqlc.arg('max')
;

--
-- INSERTS
--

-- name: CreateFile :execlastid
INSERT INTO Files (
    path, name, type, size, duration, bitrate,
    color_depth, resolution, sample_freq, 
    bits_per_sample, audio_channels, hash, hash_algo,
	added, parsed
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
;

-- name: CreatePerformer :execlastid
INSERT INTO Performers (
    slug, first_name, middle_name, last_name, rating, last_seen
)
VALUES (?, ?, ?, ?, ?, ?)
;

-- name: CreateMedia :execlastid
INSERT INTO Media (
	file_id, title, part, rating, last_seen
)
VALUES (?, ?, ?, ?, ?)
;

-- name: CreateGenre :execlastid
INSERT INTO Genres (
	id, name
)
VALUES (?, ?)
;

--
-- Create Associations
--

-- name: CreatePerformerMediaAssoc :execlastid
INSERT INTO Performs (
	performer_id, media_id
)
VALUES (?, ?)
;

-- name: CreateMediaGenreAssoc :execlastid
INSERT INTO MediaGenres (
	media_id, genre_id
)
VALUES (?, ?)
;

--
-- UPDATES
--

-- name: UpdateFile :one
UPDATE Files
SET
	path = ?,
	name = ?,
	type = ?,
	size = ?,
	duration = ?,
	bitrate = sql.narg('bitrate'),
	color_depth = ?,
	resolution = ?,
	sample_freq = ?,
	bits_per_sample = ?,
	audio_channels = ?,
	hash = ?,
	hash_algo = ?,
	added = ?,
	parsed = ?
WHERE id = sqlc.arg('id')
RETURNING *
;

-- name: UpdatePerformer :one
UPDATE Performers
SET
	slug = ?,
	first_name = ?,
	middle_name = sql.narg('middle_name'),
	last_name = sql.narg('last_name'),
	rating = ?,
	last_seen = sqlc.narg('last_seen')
WHERE id = sqlc.arg('id')
RETURNING *
;

-- name: UpdateMedia :one
UPDATE Media
SET
	file_id = ?,
	title = ?,
	part = ?,
	rating = ?,
	last_seen = sqlc.narg('last_seen')
WHERE id = sqlc.arg('id')
RETURNING *
;

-- name: UpdateGenre :one
UPDATE Genres
SET
	name = ?
WHERE id = sqlc.arg('id')
RETURNING *
;