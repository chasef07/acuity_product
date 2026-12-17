package insurance_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chasef07/acuity_product/backend/internal/insurance"
)

const secret = "synthetic-middleware-secret"

func middlewareClient(t *testing.T, handler http.HandlerFunc) *insurance.MiddlewareClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := insurance.NewMiddlewareClient(server.URL, secret, nil)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func TestValidateIsUnavailableWithoutAClearVerdict(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"server error":           respond(http.StatusInternalServerError, `{"valid":false,"errors":[{"rule":"x","message":"y"}]}`),
		"wrong secret":           respond(http.StatusUnauthorized, `{}`),
		"route not deployed":     respond(http.StatusNotFound, `404 page not found`),
		"rejection with no list": respond(http.StatusBadRequest, `{"valid":false,"errors":[]}`),
		"ok but invalid":         respond(http.StatusOK, `{"valid":false,"errors":[{"rule":"x","message":"y"}]}`),
		"no verdict":             respond(http.StatusOK, `{}`),
		"not json":               respond(http.StatusOK, `ok`),
	} {
		var rejected *insurance.ValidationError
		err := middlewareClient(t, handler).Validate(context.Background(), syntheticCatalog())
		if !errors.Is(err, insurance.ErrUnavailable) || errors.As(err, &rejected) {
			t.Errorf("%s: validate error = %v, want unavailable", name, err)
		}
	}
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	client, err := insurance.NewMiddlewareClient(closed.URL, secret, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Validate(context.Background(), syntheticCatalog()); !errors.Is(err, insurance.ErrUnavailable) {
		t.Fatalf("unreachable validate error = %v", err)
	}
}
