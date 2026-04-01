BEGIN TRANSACTION;
CREATE TABLE IF NOT EXISTS "Performers" (
	"id"	INTEGER NOT NULL,
	"slug"	TEXT NOT NULL,
	"first_name"	TEXT NOT NULL,
	"middle_name"	TEXT,
	"last_name"	TEXT,
	"rating"	INTEGER,
	"last_seen"	DATETIME,
	PRIMARY KEY("id")
);
CREATE TABLE IF NOT EXISTS "Files" (
	"id"	INTEGER NOT NULL,
	"path"	TEXT NOT NULL,
	"name"	TEXT NOT NULL,
	"type"	TEXT,
	"size"	INTEGER NOT NULL,
	"duration"	INTEGER NOT NULL,
	"bitrate"	INTEGER NOT NULL,
	"color_depth"	INTEGER NOT NULL,
	"resolution"	TEXT NOT NULL,
	"sample_freq"	INTEGER NOT NULL,
	"bits_per_sample"	INTEGER NOT NULL,
	"audio_channels"	INTEGER NOT NULL,
	"hash"	TEXT NOT NULL,
	"hash_algo"	TEXT NOT NULL,
	"added"	DATETIME NOT NULL,
	"parsed"	BOOLEAN,
	PRIMARY KEY("id")
);
CREATE TABLE IF NOT EXISTS "Genres" (
	"id"	INTEGER NOT NULL,
	"name"	TEXT NOT NULL,
	"keywords"	TEXT,
	PRIMARY KEY("id")
);
CREATE TABLE IF NOT EXISTS "MediaGenres" (
	"id"	INTEGER NOT NULL,
	"media_id"	INTEGER NOT NULL,
	"genre_id"	INTEGER NOT NULL,
	PRIMARY KEY("id"),
	FOREIGN KEY("genre_id") REFERENCES "Genres"("id"),
	FOREIGN KEY("media_id") REFERENCES "Media"("id")
);
CREATE TABLE IF NOT EXISTS "Media" (
	"id"	INTEGER NOT NULL,
	"file_id"	INTEGER NOT NULL,
	"title"	TEXT NOT NULL,
	"part"	INTEGER NOT NULL,
	"rating"	INTEGER NOT NULL,
	"last_seen"	DATETIME,
	PRIMARY KEY("id"),
	FOREIGN KEY("file_id") REFERENCES "Files"("id")
);
CREATE TABLE IF NOT EXISTS "Performs" (
	"id"	INTEGER NOT NULL,
	"performer_id"	INTEGER NOT NULL,
	"media_id"	INTEGER NOT NULL,
	PRIMARY KEY("id"),
	FOREIGN KEY("performer_id") REFERENCES "Performers"("id"),
	FOREIGN KEY("media_id") REFERENCES "Media"("id")
);

CREATE VIEW "v_performers_media_counts"
AS
	SELECT p.slug, count(*) as "media"
	FROM Performs s
	LEFT JOIN Media m ON s.movie_id = m.id
	LEFT JOIN Performers p ON s.actor_id = p.id
	GROUP BY p.slug
	ORDER BY movies DESC;
	
CREATE VIEW "v_performers_movies"
AS
	SELECT p.slug, p.first_name, p.middle_name, p.last_name, m.id, m.title
	FROM Performs s
	LEFT JOIN Media m ON s.movie_id = m.id
	LEFT JOIN Performers p ON s.actor_id = p.id
	ORDER BY p.slug, m.title;
	
CREATE VIEW "v_performers_media_files" 
AS
	SELECT p.slug, p.first_name, p.middle_name, p.last_name, m.id, m.title, f.path, f.name, f.size, f.hash
	FROM Performs s
	LEFT JOIN Media m ON s.movie_id = m.id
	LEFT JOIN Performers p ON s.actor_id = p.id
	LEFT JOIN Files f ON m.file_id = f.id
	ORDER BY p.slug, m.title;
	
CREATE UNIQUE INDEX IF NOT EXISTS "performer_name" ON "Performers" (
	"first_name",
	"middle_name",
	"last_name"
);
CREATE INDEX IF NOT EXISTS "ix_Performers_last_seen" ON "Performers" (
	"last_seen"
);
CREATE INDEX IF NOT EXISTS "ix_Performers_slug" ON "Performers" (
	"slug"
);
CREATE UNIQUE INDEX IF NOT EXISTS "ix_Files_hash" ON "Files" (
	"hash"
);
CREATE INDEX IF NOT EXISTS "ix_Genres_name" ON "Genres" (
	"name"
);
CREATE INDEX IF NOT EXISTS "ix_Media_last_seen" ON "Media" (
	"last_seen"
);
CREATE INDEX IF NOT EXISTS "ix_Media_title" ON "Media" (
	"title"
);
COMMIT;
