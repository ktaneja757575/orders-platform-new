package main

import (
	"net/http"
	"net/http/httptest" // fake requests and answers: no real network needed
	"strings"
	"testing"

	"example.com/orders/internal/store"
)

func TestCreateOrder(t *testing.T) {
	tests := []struct {
		name string
		body string // what the customer sends
		want int    // the status code we expect
	}{
		{"good order", `{"item":"book"}`, http.StatusCreated},
		{"empty item", `{"item":""}`, http.StatusBadRequest},
		{"only spaces", `{"item":"   "}`, http.StatusBadRequest},
		{"not JSON", `hello`, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := &api{store: &store.Mem{}} // a fresh, empty store for each case
			req := httptest.NewRequest("POST", "/orders", strings.NewReader(tc.body))
			rec := httptest.NewRecorder() // records the answer instead of sending it

			a.routes().ServeHTTP(rec, req) // run the request through our real routes

			if rec.Code != tc.want {
				t.Errorf("got status %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestCreateThenList(t *testing.T) {
	a := &api{store: &store.Mem{}}
	h := a.routes()

	post := httptest.NewRequest("POST", "/orders", strings.NewReader(`{"item":"book"}`))
	h.ServeHTTP(httptest.NewRecorder(), post) // create one

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/orders", nil)) // then list

	if !strings.Contains(rec.Body.String(), `"item":"book"`) {
		t.Errorf("order is missing from the list: %s", rec.Body.String())
	}
}
