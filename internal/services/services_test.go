package services

import "testing"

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
		t.Errorf("expected artist ID 1, got %d", artist.ID)
	}
}

func TestGetArtistByIDNotFound(t *testing.T) {
	artist, err := GetArtistByID(999999)

	if err == nil {
		t.Fatal("expected error for missing artist")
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
		t.Fatal("expected search results")
	}
}
