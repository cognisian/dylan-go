--
-- QUERY
--

-- name: GetPerformer :one
SELECT *
FROM Performers
WHERE slug = ?
LIMIT 1
;

-- name: GetPerformerById :one
SELECT *
FROM Performers
WHERE id = ?
LIMIT 1;

-- name: GetFile :one
SELECT *
FROM Files
WHERE id = ?
LIMIT 1
;

--
-- VIEWS
--

-- name: GetPerformerMedia :one
SELECT sqlc.embed(p), sqlc.embed(m)
FROM Performs s
LEFT JOIN Media m ON s.media_id = m.id
LEFT JOIN Performers p ON s.performer_id = p.id
WHERE p.slug = ?
ORDER BY p.slug, m.title
;

-- name: GetPerformersMedia :many
SELECT sqlc.embed(p), sqlc.embed(m)
FROM Performs s
LEFT JOIN Media m ON s.media_id = m.id
LEFT JOIN Performers p ON s.performer_id = p.id
ORDER BY p.slug, m.title
;

-- name: GetPerformerMediaFiles :one
SELECT sqlc.embed(p), sqlc.embed(m), sqlc.embed(f)
FROM Performs s
LEFT JOIN Media m ON s.media_id = m.id
LEFT JOIN Performers p ON s.performer_id = p.id
LEFT JOIN Files f ON m.file_id = f.id
WHERE p.slug = ?
ORDER BY p.slug, m.title;


-- name: GetPerformersMediaFiles :many
SELECT sqlc.embed(p), sqlc.embed(m), sqlc.embed(f)
FROM Performs s
LEFT JOIN Media m ON s.media_id = m.id
LEFT JOIN Performers p ON s.performer_id = p.id
LEFT JOIN Files f ON m.file_id = f.id
ORDER BY p.slug, m.title;

-- name: GetPeformerMediaCounts :one
SELECT p.slug, count(*) as "count"
FROM Performs s
LEFT JOIN Media m ON s.media_id = m.id
LEFT JOIN Performers p ON s.performer_id = p.id
WHERE p.slug = ?
GROUP BY p.slug
ORDER BY count DESC;

-- name: GetPeformersMediaCounts :many
SELECT p.slug, count(*) as "count"
FROM Performs s
LEFT JOIN Media m ON s.media_id = m.id
LEFT JOIN Performers p ON s.performer_id = p.id
GROUP BY p.slug
ORDER BY count DESC;

-- name: GetRandomPerformers :many
SELECT *
FROM Performers
ORDER BY RANDOM()
LIMIT ?;

-- name: GetRandomMedia :many
SELECT *
FROM Media
ORDER BY RANDOM()
LIMIT ?;

-- name: GetRandomGenres :many
SELECT *
FROM Genres
ORDER BY RANDOM()
LIMIT ?;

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
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreatePerformer :execlastid
INSERT INTO Performers (
    slug, first_name, middle_name, last_name, rating, last_seen
)
VALUES (?, ?, ?, ?, ?, ?);

-- name: CreateMedia :execlastid
INSERT INTO Media (
	file_id, title, part, rating, last_seen
)
VALUES (?, ?, ?, ?, ?);

-- name: CreateGenre :execlastid
INSERT INTO Genres (
	id, name
)
VALUES (?, ?);

--
-- Create Associations
--
-- name: CreatePerformerMediaAssoc :execlastid
INSERT INTO Performs (
	performer_id, media_id
)
VALUES (?, ?);

-- name: CreateMediaGenreAssoc :execlastid
INSERT INTO MediaGenres (
	media_id, genre_id
)
VALUES (?, ?);