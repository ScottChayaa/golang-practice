package api

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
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

	request := httptest.NewRequest(http.MethodGet, "/api/demo/cumulative?start=3&end=5", nil)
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

	request := httptest.NewRequest(http.MethodGet, "/api/demo/cumulative?start=0&end=0", nil)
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

	request := httptest.NewRequest(http.MethodGet, "/api/demo/cumulative?start=5&end=3", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	assertAPIError(t, response, http.StatusBadRequest, "INVALID_RANGE", "Query parameters are invalid", []apiErrorDetails{
		{Field: "end", Message: "must be greater than or equal to start"},
	})
}

func TestCumulativeAPIRejectsInvalidQuery(t *testing.T) {
	tests := []struct {
		path    string
		details []apiErrorDetails
	}{
		{
			path: "/api/demo/cumulative",
			details: []apiErrorDetails{
				{Field: "start", Message: "is required"},
				{Field: "end", Message: "is required"},
			},
		},
		{
			path:    "/api/demo/cumulative?start=invalid&end=3",
			details: []apiErrorDetails{{Field: "start", Message: "must be an integer"}},
		},
		{
			path:    "/api/demo/cumulative?start=3&end=invalid",
			details: []apiErrorDetails{{Field: "end", Message: "must be an integer"}},
		},
		{
			path:    "/api/demo/cumulative?start=3",
			details: []apiErrorDetails{{Field: "end", Message: "is required"}},
		},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			router := NewRouter()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			assertAPIError(t, response, http.StatusBadRequest, "INVALID_QUERY", "Query parameters are invalid", test.details)
		})
	}
}

func TestCreateOrder(t *testing.T) {
	router := NewRouter()
	requestBody, err := json.Marshal(validCreateOrderBody())
	if err != nil {
		t.Fatalf("failed to encode request: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewReader(requestBody))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, response.Code, response.Body.String())
	}

	var body struct {
		OrderID       string    `json:"order_id"`
		ProductName   string    `json:"product_name"`
		CustomerName  string    `json:"customer_name"`
		CustomerEmail string    `json:"customer_email"`
		CustomerPhone string    `json:"customer_phone"`
		Quantity      int       `json:"quantity"`
		UnitPrice     float64   `json:"unit_price"`
		Currency      string    `json:"currency"`
		Status        string    `json:"status"`
		DeliveryDate  string    `json:"delivery_date"`
		ProductURL    string    `json:"product_url"`
		Notes         string    `json:"notes"`
		Labels        []string  `json:"labels"`
		CreatedAt     time.Time `json:"created_at"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.OrderID != "order-1" || body.ProductName != "Keyboard" || body.Quantity != 2 ||
		body.CustomerName != "Taylor Swift" || body.CustomerEmail != "taylor@example.com" ||
		body.CustomerPhone != "+12025550123" ||
		body.UnitPrice != 99.95 || body.Currency != "USD" || body.Status != "pending" ||
		body.DeliveryDate != "2026-12-24" || body.ProductURL != "https://example.com/keyboard" ||
		body.Notes != "Gift wrap" || !reflect.DeepEqual(body.Labels, []string{"hardware", "office"}) {
		t.Errorf("unexpected created order: %+v", body)
	}
	if body.CreatedAt.IsZero() || body.CreatedAt.Location() != time.UTC {
		t.Errorf("expected server-generated UTC created_at, got %v", body.CreatedAt)
	}
}

func TestCreateOrderRejectsInvalidBody(t *testing.T) {
	tests := []struct {
		name    string
		body    map[string]any
		rawBody string
		details []apiErrorDetails
	}{
		{
			name: "missing fields",
			body: map[string]any{},
			details: []apiErrorDetails{
				{Field: "order_id", Message: "is required"},
				{Field: "product_name", Message: "is required"},
				{Field: "customer_name", Message: "is required"},
				{Field: "customer_email", Message: "is required"},
				{Field: "customer_phone", Message: "is required"},
				{Field: "quantity", Message: "is required"},
				{Field: "unit_price", Message: "is required"},
				{Field: "currency", Message: "is required"},
				{Field: "status", Message: "is required"},
			},
		},
		{
			name:    "order ID is too short",
			body:    withCreateOrderFields(map[string]any{"order_id": "ab"}),
			details: []apiErrorDetails{{Field: "order_id", Message: "must have at least 3"}},
		},
		{
			name:    "product name is too long",
			body:    withCreateOrderFields(map[string]any{"product_name": strings.Repeat("x", 201)}),
			details: []apiErrorDetails{{Field: "product_name", Message: "must have at most 200"}},
		},
		{
			name:    "email is invalid",
			body:    withCreateOrderFields(map[string]any{"customer_email": "not-an-email"}),
			details: []apiErrorDetails{{Field: "customer_email", Message: "must be a valid email address"}},
		},
		{
			name:    "phone must use international format",
			body:    withCreateOrderFields(map[string]any{"customer_phone": "not-a-phone"}),
			details: []apiErrorDetails{{Field: "customer_phone", Message: "must be a valid international phone number"}},
		},
		{
			name:    "quantity must be positive",
			body:    withCreateOrderFields(map[string]any{"quantity": 0}),
			details: []apiErrorDetails{{Field: "quantity", Message: "must be greater than or equal to 1"}},
		},
		{
			name:    "quantity must not exceed the limit",
			body:    withCreateOrderFields(map[string]any{"quantity": 10001}),
			details: []apiErrorDetails{{Field: "quantity", Message: "must be less than or equal to 10000"}},
		},
		{
			name:    "quantity must be an integer",
			body:    withCreateOrderFields(map[string]any{"quantity": "two"}),
			details: []apiErrorDetails{{Field: "quantity", Message: "has an invalid type"}},
		},
		{
			name:    "unit price must be positive",
			body:    withCreateOrderFields(map[string]any{"unit_price": 0}),
			details: []apiErrorDetails{{Field: "unit_price", Message: "must be greater than 0"}},
		},
		{
			name:    "unit price must not exceed the limit",
			body:    withCreateOrderFields(map[string]any{"unit_price": 1000001}),
			details: []apiErrorDetails{{Field: "unit_price", Message: "must be less than or equal to 1000000"}},
		},
		{
			name:    "currency must be supported",
			body:    withCreateOrderFields(map[string]any{"currency": "EUR"}),
			details: []apiErrorDetails{{Field: "currency", Message: "must be one of the allowed values"}},
		},
		{
			name:    "status must be supported",
			body:    withCreateOrderFields(map[string]any{"status": "unknown"}),
			details: []apiErrorDetails{{Field: "status", Message: "must be one of the allowed values"}},
		},
		{
			name:    "delivery date must use ISO date format",
			body:    withCreateOrderFields(map[string]any{"delivery_date": "24/12/2026"}),
			details: []apiErrorDetails{{Field: "delivery_date", Message: "must match the date format 2006-01-02"}},
		},
		{
			name:    "product URL must be valid",
			body:    withCreateOrderFields(map[string]any{"product_url": "not a URL"}),
			details: []apiErrorDetails{{Field: "product_url", Message: "must be a valid URL"}},
		},
		{
			name:    "notes are too long",
			body:    withCreateOrderFields(map[string]any{"notes": strings.Repeat("x", 501)}),
			details: []apiErrorDetails{{Field: "notes", Message: "must have at most 500"}},
		},
		{
			name:    "too many labels",
			body:    withCreateOrderFields(map[string]any{"labels": []string{"a1", "b2", "c3", "d4", "e5", "f6"}}),
			details: []apiErrorDetails{{Field: "labels", Message: "must have at most 5"}},
		},
		{
			name:    "label is too short",
			body:    withCreateOrderFields(map[string]any{"labels": []string{"x"}}),
			details: []apiErrorDetails{{Field: "labels[0]", Message: "must have at least 2"}},
		},
		{
			name:    "blank product name",
			body:    withCreateOrderFields(map[string]any{"product_name": "   "}),
			details: []apiErrorDetails{{Field: "product_name", Message: "must not be blank"}},
		},
		{
			name:    "blank customer name",
			body:    withCreateOrderFields(map[string]any{"customer_name": "   "}),
			details: []apiErrorDetails{{Field: "customer_name", Message: "must not be blank"}},
		},
		{
			name: "all blank names are reported together",
			body: withCreateOrderFields(map[string]any{"product_name": "   ", "customer_name": "   "}),
			details: []apiErrorDetails{
				{Field: "product_name", Message: "must not be blank"},
				{Field: "customer_name", Message: "must not be blank"},
			},
		},
		{
			name:    "order ID padding does not count toward length",
			body:    withCreateOrderFields(map[string]any{"order_id": " a "}),
			details: []apiErrorDetails{{Field: "order_id", Message: "must have at least 3"}},
		},
		{
			name:    "product URL must use HTTP",
			body:    withCreateOrderFields(map[string]any{"product_url": "ftp://example.com"}),
			details: []apiErrorDetails{{Field: "product_url", Message: "must be a valid URL"}},
		},
		{
			name:    "labels must be unique",
			body:    withCreateOrderFields(map[string]any{"labels": []string{"office", "office"}}),
			details: []apiErrorDetails{{Field: "labels", Message: "must not contain duplicates"}},
		},
		{
			name:    "shipped order requires delivery date",
			body:    withCreateOrderFields(map[string]any{"status": "shipped", "delivery_date": ""}),
			details: []apiErrorDetails{{Field: "delivery_date", Message: "is required"}},
		},
		{
			name:    "malformed JSON",
			rawBody: `{"order_id":`,
			details: []apiErrorDetails{{Field: "body", Message: "contains invalid JSON or values"}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := []byte(test.rawBody)
			if test.rawBody == "" {
				var err error
				body, err = json.Marshal(test.body)
				if err != nil {
					t.Fatalf("failed to encode request: %v", err)
				}
			}
			router := NewRouter()
			request := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			assertAPIError(t, response, http.StatusBadRequest, "INVALID_BODY", "Request body is invalid", test.details)
		})
	}
}

func TestCreateOrderOptionalFieldsCanBeOmitted(t *testing.T) {
	body := validCreateOrderBody()
	delete(body, "delivery_date")
	delete(body, "product_url")
	delete(body, "notes")
	delete(body, "labels")

	requestBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to encode request: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewReader(requestBody))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "delivery_date") ||
		strings.Contains(response.Body.String(), "product_url") ||
		strings.Contains(response.Body.String(), "notes") ||
		strings.Contains(response.Body.String(), "labels") {
		t.Errorf("expected omitted optional fields in response, got %s", response.Body.String())
	}
}

func TestCreateOrderRejectsDuplicateOrderID(t *testing.T) {
	router := NewRouter()
	bodies := []map[string]any{
		validCreateOrderBody(),
		withCreateOrderFields(map[string]any{
			"order_id":     " order-1 ",
			"product_name": " Keyboard ",
		}),
	}

	for i, body := range bodies {
		requestBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to encode request: %v", err)
		}
		request := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewReader(requestBody))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)

		if i == 0 {
			if response.Code != http.StatusCreated {
				t.Fatalf("expected status %d, got %d", http.StatusCreated, response.Code)
			}
		} else {
			assertAPIError(t, response, http.StatusConflict, "ORDER_ID_EXISTS", "Order already exists", []apiErrorDetails{
				{Field: "order_id", Message: "already exists"},
			})
		}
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

func assertAPIError(t *testing.T, response *httptest.ResponseRecorder, status int, code, message string, details []apiErrorDetails) {
	t.Helper()

	if response.Code != status {
		t.Fatalf("expected status %d, got %d", status, response.Code)
	}

	var body apiErrorResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if body.Error.Code != code {
		t.Errorf("expected error code %q, got %q", code, body.Error.Code)
	}
	if body.Error.Message != message {
		t.Errorf("expected error message %q, got %q", message, body.Error.Message)
	}
	if !reflect.DeepEqual(body.Error.Details, details) {
		t.Errorf("expected error details %#v, got %#v", details, body.Error.Details)
	}
}

func validCreateOrderBody() map[string]any {
	return map[string]any{
		"order_id":       "order-1",
		"product_name":   "Keyboard",
		"customer_name":  "Taylor Swift",
		"customer_email": "taylor@example.com",
		"customer_phone": "+12025550123",
		"quantity":       2,
		"unit_price":     99.95,
		"currency":       "USD",
		"status":         "pending",
		"delivery_date":  "2026-12-24",
		"product_url":    "https://example.com/keyboard",
		"notes":          "Gift wrap",
		"labels":         []string{"hardware", "office"},
	}
}

func withCreateOrderFields(overrides map[string]any) map[string]any {
	body := validCreateOrderBody()
	maps.Copy(body, overrides)
	return body
}
