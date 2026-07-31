package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"groupie-tracker/internal/models"
)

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
	return &models.Artist{ID: id, Name: "Queen"}, nil
}

func (m *MockArtistService) GetArtistDetails(id int) (models.ArtistPageData, error) {
	if m.ShouldFail || id == 999 {
		return models.ArtistPageData{}, errors.New("artist details not found")
	}
	return models.ArtistPageData{
		Artist: models.Artist{ID: id, Name: "Queen"},
	}, nil
}

func (m *MockArtistService) ArtistExists(id int) (bool, error) {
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
// 1. Test Home Handler
// ---------------------------------------------------------------------------

func TestHomeHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		url            string
		serviceFail    bool
		expectedStatus int
	}{
		{
			name:           "Valid GET request",
			method:         http.MethodGet,
			url:            "/",
			serviceFail:    false,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid HTTP method (POST)",
			method:         http.MethodPost,
			url:            "/",
			serviceFail:    false,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "Strict path check (404 catch-all)",
			method:         http.MethodGet,
			url:            "/invalid-path",
			serviceFail:    false,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Service internal error (500)",
			method:         http.MethodGet,
			url:            "/",
			serviceFail:    true,
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockArtistSvc := &MockArtistService{ShouldFail: tt.serviceFail}
			mockSearchSvc := &MockSearchService{}
			handler := NewHandler(mockArtistSvc, mockSearchSvc)

			req := httptest.NewRequest(tt.method, tt.url, nil)
			rr := httptest.NewRecorder()

			handler.Home(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("%s: expected status %d, got %d", tt.name, tt.expectedStatus, rr.Code)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// 2. Test Artist Handler
// ---------------------------------------------------------------------------

func TestArtistHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		url            string
		serviceFail    bool
		expectedStatus int
	}{
		{
			name:           "Valid artist ID GET request",
			method:         http.MethodGet,
			url:            "/artist?id=1",
			serviceFail:    false,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid HTTP method (POST)",
			method:         http.MethodPost,
			url:            "/artist?id=1",
			serviceFail:    false,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "Missing or invalid query parameter (Bad Request)",
			method:         http.MethodGet,
			url:            "/artist?id=abc",
			serviceFail:    false,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Non-existent artist ID (404 Not Found)",
			method:         http.MethodGet,
			url:            "/artist?id=999",
			serviceFail:    false,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Service failure (500)",
			method:         http.MethodGet,
			url:            "/artist?id=1",
			serviceFail:    true,
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockArtistSvc := &MockArtistService{ShouldFail: tt.serviceFail}
			mockSearchSvc := &MockSearchService{}
			handler := NewHandler(mockArtistSvc, mockSearchSvc)

			req := httptest.NewRequest(tt.method, tt.url, nil)
			rr := httptest.NewRecorder()

			handler.Artist(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("%s: expected status %d, got %d", tt.name, tt.expectedStatus, rr.Code)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// 3. Test Search Handler
// ---------------------------------------------------------------------------

func TestSearchHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		url            string
		serviceFail    bool
		expectedStatus int
	}{
		{
			name:           "Valid search query",
			method:         http.MethodGet,
			url:            "/search?q=queen",
			serviceFail:    false,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Empty search query (Redirects to /)",
			method:         http.MethodGet,
			url:            "/search?q=",
			serviceFail:    false,
			expectedStatus: http.StatusSeeOther,
		},
		{
			name:           "Invalid HTTP method (POST)",
			method:         http.MethodPost,
			url:            "/search?q=queen",
			serviceFail:    false,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "Search service failure (500)",
			method:         http.MethodGet,
			url:            "/search?q=queen",
			serviceFail:    true,
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockArtistSvc := &MockArtistService{}
			mockSearchSvc := &MockSearchService{ShouldFail: tt.serviceFail}
			handler := NewHandler(mockArtistSvc, mockSearchSvc)

			req := httptest.NewRequest(tt.method, tt.url, nil)
			rr := httptest.NewRecorder()

			handler.Search(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("%s: expected status %d, got %d", tt.name, tt.expectedStatus, rr.Code)
			}
		})
	}
}
