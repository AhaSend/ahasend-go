package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/stretchr/testify/assert"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name     string
		apiErr   *APIError
		expected string
	}{
		{
			name: "Basic error",
			apiErr: &APIError{
				Type:       ErrorTypeValidation,
				StatusCode: 400,
				Message:    "Invalid request",
			},
			expected: "validation error (HTTP 400): Invalid request",
		},
		{
			name: "Error with code",
			apiErr: &APIError{
				Type:       ErrorTypeAuthentication,
				StatusCode: 401,
				Message:    "Invalid API key",
				Code:       "AUTH_001",
			},
			expected: "authentication error (HTTP 401): Invalid API key [code: AUTH_001]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.apiErr.Error())
		})
	}
}

func TestAPIError_IsRetryable(t *testing.T) {
	tests := []struct {
		name      string
		errorType ErrorType
		retryable bool
	}{
		{"RateLimit", ErrorTypeRateLimit, true},
		{"Server", ErrorTypeServer, true},
		{"Network", ErrorTypeNetwork, true},
		{"Validation", ErrorTypeValidation, false},
		{"Authentication", ErrorTypeAuthentication, false},
		{"Permission", ErrorTypePermission, false},
		{"NotFound", ErrorTypeNotFound, false},
		{"Conflict", ErrorTypeConflict, false},
		{"IdempotencyConflict", ErrorTypeIdempotencyConflict, true},
		{"Idempotency", ErrorTypeIdempotency, false},
		{"PreconditionFailed", ErrorTypePreconditionFailed, false},
		{"Unknown", ErrorTypeUnknown, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiErr := &APIError{Type: tt.errorType}
			assert.Equal(t, tt.retryable, apiErr.IsRetryable())
		})
	}
}

func TestParseAPIError(t *testing.T) {
	t.Run("Basic error response", func(t *testing.T) {
		resp := httptest.NewRecorder()
		resp.WriteHeader(http.StatusBadRequest)
		resp.Body.WriteString(`{"message": "Invalid email format"}`)

		httpResp := resp.Result()
		body := []byte(`{"message": "Invalid email format"}`)

		apiErr := ParseAPIError(httpResp, body)

		assert.Equal(t, ErrorTypeValidation, apiErr.Type)
		assert.Equal(t, 400, apiErr.StatusCode)
		assert.Equal(t, `{"message": "Invalid email format"}`, apiErr.Message)
		assert.Equal(t, body, apiErr.Raw)
	})

	t.Run("Refused AhaML", func(t *testing.T) {
		resp := httptest.NewRecorder()
		resp.WriteHeader(http.StatusBadRequest)
		body := []byte(`{"message":"content.markup has 1 problem","errors":[{"code":"bad_url","message":"Image src must be an https:// URL","line":3,"column":10,"path":"Email > Image[1]"}]}`)

		apiErr := ParseAPIError(resp.Result(), body)

		assert.Equal(t, string(body), apiErr.Message)
		assert.Equal(t, []common.MarkupProblem{{
			Code:    "bad_url",
			Message: "Image src must be an https:// URL",
			Line:    3,
			Column:  10,
			Path:    "Email > Image[1]",
		}}, apiErr.Errors)
	})

	t.Run("Errors that are not problems", func(t *testing.T) {
		resp := httptest.NewRecorder()
		resp.WriteHeader(http.StatusBadRequest)

		for _, body := range []string{`{"message":"x","errors":["y"]}`, `{"message":"x","errors":[{"field":"name"}]}`, `not json`} {
			apiErr := ParseAPIError(resp.Result(), []byte(body))
			assert.Nil(t, apiErr.Errors, body)
		}
	})

	t.Run("Rate limit with retry-after", func(t *testing.T) {
		resp := httptest.NewRecorder()
		resp.Header().Set("Retry-After", "60")
		resp.Header().Set("X-Request-Id", "req-123")
		resp.WriteHeader(http.StatusTooManyRequests)

		httpResp := resp.Result()
		body := []byte(`Rate limit exceeded`)

		apiErr := ParseAPIError(httpResp, body)

		assert.Equal(t, ErrorTypeRateLimit, apiErr.Type)
		assert.Equal(t, 429, apiErr.StatusCode)
		assert.Equal(t, 60, apiErr.RetryAfter)
		assert.Equal(t, "req-123", apiErr.RequestID)
	})

	t.Run("Empty body", func(t *testing.T) {
		resp := httptest.NewRecorder()
		resp.WriteHeader(http.StatusInternalServerError)

		httpResp := resp.Result()
		body := []byte{}

		apiErr := ParseAPIError(httpResp, body)

		assert.Equal(t, ErrorTypeServer, apiErr.Type)
		assert.Equal(t, 500, apiErr.StatusCode)
		assert.Equal(t, "Internal Server Error", apiErr.Message)
	})
}

func TestDetermineErrorType(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   ErrorType
	}{
		{http.StatusBadRequest, ErrorTypeValidation},
		{http.StatusUnauthorized, ErrorTypeAuthentication},
		{http.StatusForbidden, ErrorTypePermission},
		{http.StatusNotFound, ErrorTypeNotFound},
		{http.StatusConflict, ErrorTypeConflict},
		{http.StatusUnprocessableEntity, ErrorTypeIdempotency},
		{http.StatusPreconditionFailed, ErrorTypePreconditionFailed},
		{http.StatusTooManyRequests, ErrorTypeRateLimit},
		{http.StatusInternalServerError, ErrorTypeServer},
		{http.StatusBadGateway, ErrorTypeServer},
		{http.StatusServiceUnavailable, ErrorTypeServer},
		{http.StatusGatewayTimeout, ErrorTypeServer},
		{505, ErrorTypeServer},  // Other 5xx
		{418, ErrorTypeUnknown}, // I'm a teapot
	}

	for _, tt := range tests {
		t.Run(http.StatusText(tt.statusCode), func(t *testing.T) {
			assert.Equal(t, tt.expected, determineErrorType(tt.statusCode))
		})
	}
}

func TestNetworkError(t *testing.T) {
	t.Run("Error with operation", func(t *testing.T) {
		cause := errors.New("connection timeout")
		netErr := &NetworkError{
			Op:  "GET /api/messages",
			Err: cause,
		}

		assert.Equal(t, "network error during GET /api/messages: connection timeout", netErr.Error())
		assert.ErrorIs(t, netErr, cause)
		assert.True(t, netErr.IsRetryable())
	})

	t.Run("Error without operation", func(t *testing.T) {
		netErr := &NetworkError{
			Err: errors.New("DNS lookup failed"),
		}

		assert.Equal(t, "network error: DNS lookup failed", netErr.Error())
		assert.True(t, netErr.IsRetryable())
	})
}
