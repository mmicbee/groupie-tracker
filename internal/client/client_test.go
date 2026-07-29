package client

import "testing"

func TestGetArtists(t *testing.T) {
	artists, err := GetArtists()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(artists) == 0 {
		t.Fatal("expected artists, got empty list")
	}
}

func TestGetLocations(t *testing.T) {
	locations, err := GetLocations()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(locations.Index) == 0 {
		t.Fatal("expected locations, got empty response")
	}
}

func TestGetDates(t *testing.T) {
	dates, err := GetDates()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(dates.Index) == 0 {
		t.Fatal("expected dates, got empty response")
	}
}

func TestGetRelations(t *testing.T) {
	relations, err := GetRelations()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(relations.Index) == 0 {
		t.Fatal("expected relations, got empty response")
	}
}
