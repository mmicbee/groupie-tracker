package services

import (
	"testing"
)

func TestGetAllArtists(t *testing.T) {
	artists, err := GetAllArtists()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(artists) == 0 {
		t.Fatal("expected artists but got empty list")
	}
}

func TestGetArtistByID(t *testing.T) {
	artist, err := GetArtistByID(1)

	if err != nil {
		t.Fatalf("expected artist, got error: %v", err)
	}

	if artist.ID != 1 {
		t.Errorf("expected ID 1, got %d", artist.ID)
	}
}

func TestGetArtistByIDNotFound(t *testing.T) {
	artist, err := GetArtistByID(999999)

	if err == nil {
		t.Fatal("expected error but got nil")
	}

	if artist != nil {
		t.Fatal("expected nil artist")
	}
}

func TestArtistExists(t *testing.T) {
	exists, err := ArtistExists(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !exists {
		t.Fatal("expected artist to exist")
	}
}

func TestArtistDoesNotExist(t *testing.T) {
	exists, err := ArtistExists(999999)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if exists {
		t.Fatal("expected artist not to exist")
	}
}

func TestSearchArtists(t *testing.T) {
	results, err := SearchArtists("queen")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected results")
	}
}

func TestSearchArtistsByMember(t *testing.T) {
	results, err := SearchArtistsByMember("freddie")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected results")
	}

	found := false

	for _, artist := range results {
		if artist.Name == "Queen" {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("expected Queen in results")
	}
}

func TestSearchArtistsByAlbum(t *testing.T) {
	results, err := SearchArtistsByAlbum("2000")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected search results")
	}
}

func TestSearchArtistsByCreationYear(t *testing.T) {
	results, err := SearchArtistsByCreationYear("1968")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected search results")
	}
}
