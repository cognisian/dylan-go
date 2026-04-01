--
-- TABLES
--
CREATE TABLE Performers (
	"id"	INTEGER NOT NULL,
	"slug"	TEXT NOT NULL,
	"first_name"	TEXT NOT NULL,
	"middle_name"	TEXT,
	"last_name"	TEXT,
	"rating"	INTEGER DEFAULT 0,
	"last_seen"	DATETIME,
	PRIMARY KEY("id")
);

CREATE TABLE Files (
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

CREATE TABLE Genres (
	"id"	INTEGER NOT NULL,
	"name"	TEXT NOT NULL,
	PRIMARY KEY("id")
);

CREATE TABLE Media (
	"id"	INTEGER NOT NULL,
	"file_id"	INTEGER NOT NULL,
	"title"	TEXT NOT NULL,
	"part"	INTEGER NOT NULL,
	"rating"	INTEGER NOT NULL,
	"last_seen"	DATETIME,
	PRIMARY KEY("id"),
	FOREIGN KEY("file_id") REFERENCES "Files"("id")
);

CREATE TABLE Performs (
	"id"	INTEGER NOT NULL,
	"performer_id"	INTEGER NOT NULL,
	"media_id"	INTEGER NOT NULL,
	PRIMARY KEY("id"),
	FOREIGN KEY("performer_id") REFERENCES "Performers"("id"),
	FOREIGN KEY("media_id") REFERENCES "Media"("id")
);

CREATE TABLE MediaGenres (
	"id"	INTEGER NOT NULL,
	"media_id"	INTEGER NOT NULL,
	"genre_id"	INTEGER NOT NULL,
	PRIMARY KEY("id"),
	FOREIGN KEY("genre_id") REFERENCES "Genres"("id"),
	FOREIGN KEY("media_id") REFERENCES "Media"("id")
);