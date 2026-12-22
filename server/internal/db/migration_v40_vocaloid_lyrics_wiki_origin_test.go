package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"moesekai/server/internal/model"
)

const v40VocaloidFandomOriginCheck = "CHECK ((provider='vocaloid_fandom' AND origin IN ('https://vocaloid.fandom.com','https://projectsekai.fandom.com','https://vocaloidlyrics.miraheze.org')) OR"

// withV40ArtifactOrigins is the definition v40 leaves behind for a schema
// object an earlier migration's test compares after opening the database.
func withV40ArtifactOrigins(name, definition string) string {
	if name != "table/song_lyrics_source_artifacts" {
		return definition
	}
	return strings.Replace(definition, v37VocaloidFandomOriginCheck, v40VocaloidFandomOriginCheck, 1)
}

func TestMigrationV40RebuildsSongLyricsSourceArtifactsVerbatim(t *testing.T) {
	if strings.Contains(migrationV40VocaloidLyricsWikiOriginSQL, "_v36") ||
		strings.Count(migrationV40VocaloidLyricsWikiOriginSQL, "song_lyrics_source_artifacts_v39") !=
			strings.Count(migrationV37ProjectSekaiFandomOriginSQL, "song_lyrics_source_artifacts_v36") ||
		strings.Count(migrationV40VocaloidLyricsWikiOriginSQL, v40VocaloidFandomOriginCheck) != 1 {
		t.Fatalf("v40 is not the v37 rebuild with the wider origin list:\n%s", migrationV40VocaloidLyricsWikiOriginSQL)
	}

	path := filepath.Join(t.TempDir(), "v39.db")
	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(ON)&_txlock=immediate")
	if err != nil {
		t.Fatal(err)
	}
	database := &DB{DB: raw, path: path}
	if err := database.applySchema(); err != nil {
		t.Fatal(err)
	}
	if err := database.applyMigrations(migrations[:39]); err != nil {
		t.Fatal(err)
	}
	seedV36LyricsSourceGraph(t, raw)
	if err := insertV37SourceFixture(raw, 9001, 9001, v37FixedIdentity(model.LyricsSourceProviderVocaloidFandom,
		model.LyricsSourceOriginProjectSekaiFandom, "Synthetic_(Song)", 375274, "full-sekai-9001", "revision:vocaloid_fandom:375274")); err != nil {
		t.Fatal(err)
	}
	if err := database.ensureRuntimeInvariants(context.Background()); err != nil {
		t.Fatal(err)
	}

	miraheze := v37FixedIdentity(model.LyricsSourceProviderVocaloidFandom, model.LyricsSourceOriginVocaloidLyricsWiki,
		"Synthetic_(Song)", 1948042, "full-vocaloid-9002", "revision:vocaloid_fandom:1948042")
	tx, err := raw.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := insertV37SourceFixture(tx, 9002, 9002, miraheze); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("v39 miraheze artifact error=%v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}

	beforeSchema := v37SchemaObjects(t, raw)
	beforeRows := v37TableRowDigests(t, raw)
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	migrated, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer migrated.Close()
	var version, count int
	if err := migrated.QueryRow(`SELECT MAX(version),COUNT(*) FROM schema_migrations`).Scan(&version, &count); err != nil ||
		version != 40 || count != 40 {
		t.Fatalf("schema version=%d count=%d err=%v", version, count, err)
	}
	if _, err := os.Stat(path + ".pre-migration-v40.bak"); err != nil {
		t.Fatalf("pre-migration backup: %v", err)
	}

	afterSchema := v37SchemaObjects(t, migrated.DB)
	if len(afterSchema) != len(beforeSchema) {
		t.Fatalf("schema object count before=%d after=%d", len(beforeSchema), len(afterSchema))
	}
	if withV40ArtifactOrigins("table/song_lyrics_source_artifacts", beforeSchema["table/song_lyrics_source_artifacts"]) ==
		beforeSchema["table/song_lyrics_source_artifacts"] {
		t.Fatal("v39 artifact DDL lacks the pinned origin CHECK")
	}
	for name, before := range beforeSchema {
		if after := afterSchema[name]; after != withV40ArtifactOrigins(name, before) {
			t.Fatalf("schema object %s changed\nbefore=%s\nafter=%s", name, before, after)
		}
	}
	afterRows := v37TableRowDigests(t, migrated.DB)
	if len(afterRows) != len(beforeRows) {
		t.Fatalf("table count before=%d after=%d", len(beforeRows), len(afterRows))
	}
	for table, before := range beforeRows {
		if afterRows[table] != before {
			t.Fatalf("table %s rows changed: before=%s after=%s", table, before, afterRows[table])
		}
	}
	assertNoForeignKeyViolations(t, migrated.DB)

	if _, err := migrated.Exec(`UPDATE song_lyrics_source_artifacts SET section='changed'`); err == nil ||
		!strings.Contains(err.Error(), "immutable") {
		t.Fatalf("artifact update error=%v", err)
	}
	if _, err := migrated.Exec(`DELETE FROM song_lyrics_source_artifacts`); err == nil ||
		!strings.Contains(err.Error(), "immutable") {
		t.Fatalf("artifact delete error=%v", err)
	}
	if err := insertV37SourceFixture(migrated.DB, 9002, 9002, miraheze); err != nil {
		t.Fatalf("v40 miraheze artifact: %v", err)
	}
	for name, identity := range map[string]model.LyricsSourceFixedIdentity{
		"other miraheze wiki": v37FixedIdentity(model.LyricsSourceProviderVocaloidFandom, "https://evil.miraheze.org",
			"Synthetic_(Song)", 1948043, "full-vocaloid-9003", "revision:vocaloid_fandom:1948043"),
		"miraheze origin for moegirl": v37FixedIdentity(model.LyricsSourceProviderMoegirl,
			model.LyricsSourceOriginVocaloidLyricsWiki, "Synthetic_(Song)", 1948044, "full-vocaloid-9004", "revision:moegirl:1948044"),
	} {
		t.Run(name, func(t *testing.T) {
			tx, err := migrated.Begin()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if err := insertV37SourceFixture(tx, 9100+identity.RevisionID%10, 9100+identity.RevisionID%10, identity); err == nil ||
				!strings.Contains(err.Error(), "CHECK constraint failed") {
				t.Fatalf("error=%v", err)
			}
		})
	}
}
