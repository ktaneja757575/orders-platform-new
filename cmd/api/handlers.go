package main

import (
	"context"
	"encoding/json" // Go values <-> JSON text
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"example.com/orders/internal/store" // our own package: module name + folder
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// api holds what the handlers need
// store is the interface, so memory or a database both fit
type api struct {
	store store.Store
}

// healthz answers one question: "are you alive?"
func healthz(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok v3")
}

func (a *api) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := a.store.Ping(ctx); err != nil {
		log.Println("not ready:", err)
		http.Error(w, "database not reachable", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprintln(w, "ready")
}

// writeJSON sends any value as JSON with a status code
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")   // 1. headers first
	w.WriteHeader(code)                                  // 2. then the status code
	if err := json.NewEncoder(w).Encode(v); err != nil { // 3. then the body
		log.Println("sending answer:", err)
	}
}

// listOrders answers GET /orders
func (a *api) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := a.store.List(r.Context())
	if err != nil {
		log.Println("list orders:", err)                                      // details for us, in the log
		http.Error(w, "something went wrong", http.StatusInternalServerError) // 500
		return                                                                // without return, the code below would run too
	}
	writeJSON(w, http.StatusOK, orders) // 200
}

// createOrder answers POST /orders
func (a *api) createOrder(w http.ResponseWriter, r *http.Request) {
	var in struct { // the shape we expect: {"item": "book"}
		Item string `json:"item"`
	}
	// r.Body is a Reader; Decode reads JSON from it and fills in
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "body must be JSON", http.StatusBadRequest) // 400: caller's mistake
		return
	}
	if strings.TrimSpace(in.Item) == "" { // empty, or only spaces
		http.Error(w, "item is required", http.StatusBadRequest)
		return
	}

	order, err := a.store.Create(r.Context(), in.Item)
	if err != nil {
		log.Println("create order:", err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, order) // 201 = created
}

// routes connects every address to its function
func (a *api) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /readyz", a.readyz)
	mux.HandleFunc("GET /orders", a.listOrders)
	mux.HandleFunc("POST /orders", a.createOrder)
	mux.Handle("GET /metrics", promhttp.Handler())
	return measure(mux)
}
