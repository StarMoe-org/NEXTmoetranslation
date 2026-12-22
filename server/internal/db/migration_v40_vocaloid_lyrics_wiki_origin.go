package db

import "strings"

// Migration v40 widens the vocaloid_fandom origin CHECK of
// song_lyrics_source_artifacts once more, to the Vocaloid Lyrics Wiki on
// Miraheze, which carries Full lyrics the Fandom wikis do not. It is the v37
// rebuild with the wider list and its own predecessor name; v37 is applied
// history and pinned by its checksum, so deriving from it cannot drift.
var migrationV40VocaloidLyricsWikiOriginSQL = strings.NewReplacer(
	"song_lyrics_source_artifacts_v36", "song_lyrics_source_artifacts_v39",
	"'https://projectsekai.fandom.com')", "'https://projectsekai.fandom.com','https://vocaloidlyrics.miraheze.org')",
).Replace(migrationV37ProjectSekaiFandomOriginSQL)
