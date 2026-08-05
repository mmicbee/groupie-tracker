package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"groupie-tracker/internal/models"
)

func setupTestDir(t *testing.T) {
	t.Helper()

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	err = os.Chdir(root)
	if err != nil {
		t.Fatal(err)
	}
}

// ---------------------------------------------------------------------------
// Mock Services
// ---------------------------------------------------------------------------

type MockArtistService struct {
	ShouldFail bool
}

func (m *MockArtistService) GetAllArtists() ([]models.Artist, error) {
	if m.ShouldFail {
		return nil, errors.New("database connection failed")
	}

	return []models.Artist{
		{ID: 1, Name: "Queen", Image: "https://example.com/queen.jpg"},
		{ID: 2, Name: "Pink Floyd", Image: "https://example.com/pinkfloyd.jpg"},
	}, nil
}

func (m *MockArtistService) GetArtistByID(id int) (*models.Artist, error) {
	if m.ShouldFail || id == 999 {
		return nil, errors.New("artist not found")
	}

	return &models.Artist{
		ID:   id,
		Name: "Queen",
	}, nil
}

func (m *MockArtistService) GetArtistDetails(id int) (*models.ArtistPageData, error) {
	if m.ShouldFail || id == 999 {
		return nil, errors.New("artist details not found")
	}

	return &models.ArtistPageData{
		Artist: models.Artist{
			ID:   id,
			Name: "Queen",
		},
	}, nil
}

func (m *MockArtistService) ArtistExists(id int) (bool, error) {
	if m.ShouldFail {
		return false, errors.New("database connection failed")
	}

	if id == 999 {
		return false, nil
	}

	return true, nil
}

type MockSearchService struct {
	ShouldFail bool
}

func (m *MockSearchService) SearchArtists(query string) ([]models.Artist, error) {
	if m.ShouldFail {
		return nil, errors.New("search service failure")
	}

	if query == "empty" {
		return []models.Artist{}, nil
	}

	return []models.Artist{
		{ID: 1, Name: "Queen"},
	}, nil
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestHomeHandler(t *testing.T) {
	setupTestDir(t)

	handler := NewHandler(
		&MockArtistService{},
		&MockSearchService{},
	)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	handler.Home(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 got %d", rr.Code)
	}
}

func TestArtistHandler(t *testing.T) {
	setupTestDir(t)

	handler := NewHandler(
		&MockArtistService{},
		&MockSearchService{},
	)

	req := httptest.NewRequest(http.MethodGet, "/artist?id=1", nil)
	rr := httptest.NewRecorder()

	handler.Artist(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 got %d", rr.Code)
	}
}

func TestArtistHandlerInvalidID(t *testing.T) {
	setupTestDir(t)

	handler := NewHandler(
		&MockArtistService{},
		&MockSearchService{},
	)

	req := httptest.NewRequest(http.MethodGet, "/artist?id=999", nil)
	rr := httptest.NewRecorder()

	handler.Artist(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404 got %d", rr.Code)
	}
}

func TestSearchHandler(t *testing.T) {
	setupTestDir(t)

	handler := NewHandler(
		&MockArtistService{},
		&MockSearchService{},
	)

	req := httptest.NewRequest(http.MethodGet, "/search?q=queen", nil)
	rr := httptest.NewRecorder()

	handler.Search(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 got %d", rr.Code)
	}
}

func TestSearchHandlerEmptyQuery(t *testing.T) {
	setupTestDir(t)

	handler := NewHandler(
		&MockArtistService{},
		&MockSearchService{},
	)

	req := httptest.NewRequest(http.MethodGet, "/search?q=", nil)
	rr := httptest.NewRecorder()

	handler.Search(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("expected 303 got %d", rr.Code)
	}
}