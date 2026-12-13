package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCumulativeAPI(t *testing.T) {
	router := NewRouter()

	request := httptest.NewRequest(http.MethodGet, "/api/cumulative?start=3&end=5", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	if body := response.Body.String(); !strings.Contains(body, `"result":12`) {
		t.Fatalf("expected result 12 in response, got %s", body)
	}
}

func TestCumulativeAPIRejectsInvalidRange(t *testing.T) {
	router := NewRouter()

	request := httptest.NewRequest(http.MethodGet, "/api/cumulative?start=5&end=3", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}
