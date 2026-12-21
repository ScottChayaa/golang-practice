package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

type apiErrorResponse struct {
	Error struct {
		Code    string            `json:"code"`
		Message string            `json:"message"`
		Details []apiErrorDetails `json:"details"`
	} `json:"error"`
}

type apiErrorDetails struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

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

func TestCumulativeAPIAcceptsZeroRange(t *testing.T) {
	router := NewRouter()

	request := httptest.NewRequest(http.MethodGet, "/api/cumulative?start=0&end=0", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	if body := response.Body.String(); !strings.Contains(body, `"result":0`) {
		t.Fatalf("expected result 0 in response, got %s", body)
	}
}

func TestCumulativeAPIRejectsInvalidRange(t *testing.T) {
	router := NewRouter()

	request := httptest.NewRequest(http.MethodGet, "/api/cumulative?start=5&end=3", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	assertAPIError(t, response, "INVALID_RANGE", []apiErrorDetails{
		{Field: "end", Message: "must be greater than or equal to start"},
	})
}

func TestCumulativeAPIRejectsInvalidQuery(t *testing.T) {
	tests := []struct {
		path    string
		details []apiErrorDetails
	}{
		{
			path: "/api/cumulative",
			details: []apiErrorDetails{
				{Field: "start", Message: "is required"},
				{Field: "end", Message: "is required"},
			},
		},
		{
			path:    "/api/cumulative?start=invalid&end=3",
			details: []apiErrorDetails{{Field: "start", Message: "must be an integer"}},
		},
		{
			path:    "/api/cumulative?start=3&end=invalid",
			details: []apiErrorDetails{{Field: "end", Message: "must be an integer"}},
		},
		{
			path:    "/api/cumulative?start=3",
			details: []apiErrorDetails{{Field: "end", Message: "is required"}},
		},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			router := NewRouter()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			assertAPIError(t, response, "INVALID_QUERY", test.details)
		})
	}
}

func TestDemoRoutes(t *testing.T) {
	tests := []struct {
		path string
		want []string
	}{
		{path: "/api/demo/ary1", want: []string{`"message":"Average value in arr x = 30"`}},
		{path: "/api/demo/ary2", want: []string{`"slice4":[33,3,5]`}},
		{path: "/api/demo/map1", want: []string{`"ageOfHeros":{"Dr.Strange":45,"IronMan":30}`}},
		{
			path: "/api/demo/map2",
			want: []string{
				`"beforeDelete":{"alison":3,"haren":1,"jim":-1,"jimmy":2}`,
				`"afterDelete":{"alison":3,"haren":1,"jimmy":2}`,
				`"lengthBeforeDelete":4`,
				`"lengthAfterDelete":3`,
			},
		},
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
			body := response.Body.String()
			for _, want := range test.want {
				if !strings.Contains(body, want) {
					t.Errorf("expected %q in response, got %s", want, body)
				}
			}
		})
	}
}

func TestMap3UsesSortedKeys(t *testing.T) {
	router := NewRouter()
	request := httptest.NewRequest(http.MethodGet, "/api/demo/map3", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	var body struct {
		RangeResult  string `json:"rangeResult"`
		SortedResult string `json:"sortedResult"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	want := "add(3,9) = 12 \n" +
		"divide(3,9) = 0 \n" +
		"minus(3,9) = -6 \n" +
		"multiply(3,9) = 27 \n"
	if body.SortedResult != want {
		t.Fatalf("expected sorted result %q, got %q", want, body.SortedResult)
	}

	for _, result := range []string{
		"add(3,9) = 12 \n",
		"divide(3,9) = 0 \n",
		"minus(3,9) = -6 \n",
		"multiply(3,9) = 27 \n",
	} {
		if !strings.Contains(body.RangeResult, result) {
			t.Errorf("expected range result to contain %q, got %q", result, body.RangeResult)
		}
	}
}

func TestConditionalDemoRoutes(t *testing.T) {
	tests := []struct {
		path       string
		statusCode int
		want       []string
	}{
		{
			path:       "/api/demo/if-else?score=85",
			statusCode: http.StatusOK,
			want:       []string{`"grade":"B"`, `"passed":true`},
		},
		{
			path:       "/api/demo/if-else?score=59",
			statusCode: http.StatusOK,
			want:       []string{`"grade":"F"`, `"passed":false`},
		},
		{
			path:       "/api/demo/if-else?score=0",
			statusCode: http.StatusOK,
			want:       []string{`"grade":"F"`, `"score":0`},
		},
		{
			path:       "/api/demo/if-else?score=100",
			statusCode: http.StatusOK,
			want:       []string{`"grade":"A"`, `"passed":true`},
		},
		{
			path:       "/api/demo/if-else",
			statusCode: http.StatusBadRequest,
			want:       []string{`"code":"INVALID_QUERY"`, `"field":"score"`, `"message":"is required"`},
		},
		{
			path:       "/api/demo/if-else?score=bad",
			statusCode: http.StatusBadRequest,
			want:       []string{`"code":"INVALID_QUERY"`, `"field":"score"`, `"message":"must be an integer"`},
		},
		{
			path:       "/api/demo/if-else?score=101",
			statusCode: http.StatusBadRequest,
			want:       []string{`"code":"INVALID_QUERY"`, `"field":"score"`, `"message":"must be less than or equal to 100"`},
		},
		{
			path:       "/api/demo/if-else?score=-1",
			statusCode: http.StatusBadRequest,
			want:       []string{`"code":"INVALID_QUERY"`, `"field":"score"`, `"message":"must be greater than or equal to 0"`},
		},
		{
			path:       "/api/demo/switch?day=1",
			statusCode: http.StatusOK,
			want:       []string{`"dayName":"Monday"`, `"isWeekend":false`},
		},
		{
			path:       "/api/demo/switch?day=6",
			statusCode: http.StatusOK,
			want:       []string{`"dayName":"Saturday"`, `"isWeekend":true`},
		},
		{
			path:       "/api/demo/switch",
			statusCode: http.StatusBadRequest,
			want:       []string{`"code":"INVALID_QUERY"`, `"field":"day"`, `"message":"is required"`},
		},
		{
			path:       "/api/demo/switch?day=invalid",
			statusCode: http.StatusBadRequest,
			want:       []string{`"code":"INVALID_QUERY"`, `"field":"day"`, `"message":"must be an integer"`},
		},
		{
			path:       "/api/demo/switch?day=8",
			statusCode: http.StatusBadRequest,
			want:       []string{`"code":"INVALID_QUERY"`, `"field":"day"`, `"message":"must be less than or equal to 7"`},
		},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			router := NewRouter()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != test.statusCode {
				t.Fatalf("expected status %d, got %d", test.statusCode, response.Code)
			}
			body := response.Body.String()
			for _, want := range test.want {
				if !strings.Contains(body, want) {
					t.Errorf("expected %q in response, got %s", want, body)
				}
			}
		})
	}
}

func assertAPIError(t *testing.T, response *httptest.ResponseRecorder, code string, details []apiErrorDetails) {
	t.Helper()

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}

	var body apiErrorResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if body.Error.Code != code {
		t.Errorf("expected error code %q, got %q", code, body.Error.Code)
	}
	if body.Error.Message != "Query parameters are invalid" {
		t.Errorf("expected standard error message, got %q", body.Error.Message)
	}
	if !reflect.DeepEqual(body.Error.Details, details) {
		t.Errorf("expected error details %#v, got %#v", details, body.Error.Details)
	}
}
