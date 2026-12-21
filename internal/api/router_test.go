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

func TestArrayDemoRoutes(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{path: "/api/demo/ary1", want: `"message":"Average value in arr x = 30"`},
		{path: "/api/demo/ary2", want: `"slice4":[33,3,5]`},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			router := NewRouter()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
			}
			if body := response.Body.String(); !strings.Contains(body, test.want) {
				t.Fatalf("expected %q in response, got %s", test.want, body)
			}
		})
	}
}
