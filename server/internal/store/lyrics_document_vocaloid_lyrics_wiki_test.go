package store

import (
	"testing"

	"moesekai/server/internal/model"
)

const lyricsDocumentMirahezeRevisionURL = "https://vocaloidlyrics.miraheze.org/wiki/Synthetic_%28Song%29?oldid=1948042"

// The Vocaloid Lyrics Wiki shares the vocaloid_fandom provider but not its
// license, so one rendition can cite CC BY-SA 4.0 for the Full side and
// Sekaipedia for the Game side.
func TestPublishLyricsDocumentServesVocaloidLyricsWikiSourceUnderItsOwnLicense(t *testing.T) {
	s := setupLyricsDocumentStore(t)
	request := lyricsDocumentTestRequest()
	request.Source.URL = "https://vocaloidlyrics.miraheze.org/wiki/Synthetic_(Song)?oldid=1948042"
	result, _ := publishLyricsDocumentForTest(t, s, request, 0)

	_, details, _, err := s.PublishedLyricsLocalizationProjection()
	if err != nil {
		t.Fatal(err)
	}
	served, ok := details[lyricsDocumentTestMusicID]
	if !ok {
		t.Fatal("projection does not serve the published document")
	}
	servedBody, err := EncodePublicLyricsV3Detail(served)
	if err != nil {
		t.Fatal(err)
	}
	if string(servedBody) != string(result.Document) {
		t.Fatalf("served detail differs from the response\nserved=%s\nresponse=%s", servedBody, result.Document)
	}
	if len(served.Renditions) != 1 || len(served.Renditions[0].Provenance) == 0 {
		t.Fatalf("served renditions=%+v", served.Renditions)
	}
	for _, attribution := range served.Renditions[0].Provenance {
		if attribution.Provider != model.LyricsSourceProviderVocaloidFandom || attribution.RevisionID != 1948042 ||
			attribution.RevisionURL != lyricsDocumentMirahezeRevisionURL || attribution.Title != "Synthetic (Song)" ||
			attribution.LicenseName != "CC BY-SA 4.0" ||
			attribution.LicenseURL != "https://creativecommons.org/licenses/by-sa/4.0/" {
			t.Fatalf("provenance=%+v", attribution)
		}
		if !validPublicV3RevisionURL(attribution) {
			t.Fatalf("revision URL %q is not canonical", attribution.RevisionURL)
		}
	}

	var origin, canonicalURL string
	if err := s.db.QueryRow(`SELECT a.origin,a.canonical_revision_url
		FROM song_lyrics_source_artifacts AS a
		JOIN song_lyrics_source_documents AS d ON d.document_id=a.document_id
		WHERE d.music_id=?`, lyricsDocumentTestMusicID).Scan(&origin, &canonicalURL); err != nil {
		t.Fatal(err)
	}
	if origin != model.LyricsSourceOriginVocaloidLyricsWiki || canonicalURL != lyricsDocumentMirahezeRevisionURL {
		t.Fatalf("stored artifact origin=%q url=%q", origin, canonicalURL)
	}
}

func TestPublicV3RejectsAVocaloidLyricsWikiAttributionUnderTheFandomLicense(t *testing.T) {
	s := setupLyricsDocumentStore(t)
	request := lyricsDocumentTestRequest()
	request.Source.URL = "https://vocaloidlyrics.miraheze.org/wiki/Synthetic_(Song)?oldid=1948042"
	publishLyricsDocumentForTest(t, s, request, 0)
	_, details, _, err := s.PublishedLyricsLocalizationProjection()
	if err != nil {
		t.Fatal(err)
	}
	served := details[lyricsDocumentTestMusicID]
	served.Renditions[0].Provenance[0].LicenseName = "CC BY-SA 3.0"
	served.Renditions[0].Provenance[0].LicenseURL = "https://creativecommons.org/licenses/by-sa/3.0/"
	if _, err := EncodePublicLyricsV3Detail(served); err == nil {
		t.Fatal("a Miraheze attribution kept the Fandom license")
	}
}
