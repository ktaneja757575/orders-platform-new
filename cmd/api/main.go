package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/orders/internal/store"
)

func chooseStore() (store.Store, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Println("storage: memory")
		return &store.Mem{}, nil
	}
	log.Println("storage: postgres") // never log the URL: it holds the password
	return store.NewPG(url)
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	st, err := chooseStore()
	if err != nil {
		log.Fatal("starting storage: ", err)
	}
	a := &api{store: st}
	port := env("PORT", "8081")
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           a.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Println("Listening on", srv.Addr)
		err := srv.ListenAndServe()

		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Println("some requests did not finish:", err)
	}

	log.Println("Gracefully Shutting Down")
}
