package day23

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type requestIDKey struct{}

func validID(id string) bool {
	// An allow-list rejects control characters before the ID reaches a header.
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
			r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func requestID(next http.Handler, requests *atomic.Int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if !validID(id) {
			id = "server-generated-id"
		}
		requests.Add(1)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(
			context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

type metricKey struct {
	route      string
	statusCode string
}

func boundedMetricKey(path string, status int) metricKey {
	// Route templates avoid a new metric series for every resource ID.
	route := "unmatched"
	switch path {
	case "/observations":
		route = "/observations"
	case "/healthz":
		route = "/healthz"
	default:
		if strings.HasPrefix(path, "/observations/") {
			route = "/observations/{id}"
		}
	}
	class := "5xx"
	switch {
	case status >= 200 && status < 300:
		class = "2xx"
	case status >= 300 && status < 400:
		class = "3xx"
	case status >= 400 && status < 500:
		class = "4xx"
	}
	return metricKey{route: route, statusCode: class}
}

func TestRequestIDAndBoundedMetric(t *testing.T) {
	var requests atomic.Int64
	handler := requestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := r.Context().Value(requestIDKey{}).(string)
		fmt.Fprint(w, id)
	}), &requests)
	for _, input := range []struct {
		header string
		want   string
	}{
		{"safe-123", "safe-123"},
		{"bad\r\nheader", "server-generated-id"},
		{strings.Repeat("x", 65), "server-generated-id"},
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-Request-ID", input.header)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Header().Get("X-Request-ID") != input.want || recorder.Body.String() != input.want {
			t.Fatalf("response id/body = %q/%q, want %q", recorder.Header().Get("X-Request-ID"), recorder.Body.String(), input.want)
		}
	}
	if requests.Load() != 3 {
		t.Fatalf("request count = %d, want 3", requests.Load())
	}
	got := boundedMetricKey("/observations/patient-secret", http.StatusCreated)
	if got != (metricKey{route: "/observations/{id}", statusCode: "2xx"}) {
		t.Fatalf("high-cardinality path produced metric key %+v", got)
	}
	if got := boundedMetricKey("/observations", http.StatusBadRequest); got != (metricKey{route: "/observations", statusCode: "4xx"}) {
		t.Fatalf("metric key = %+v", got)
	}
}
