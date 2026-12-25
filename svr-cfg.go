package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	. "github.com/homedu/quiz-drill-pad/server/utils"
)

// type M map[string]any

func startSubInfoServer(addr string) *http.Server {
	mux := http.NewServeMux()

	// mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
	// 	name := r.URL.Query().Get("name")
	// 	if name == "" {
	// 		name = "world"
	// 	}
	// 	writeJSON(w, http.StatusOK, map[string]any{
	// 		"message": "hello, " + name,
	// 	})
	// })

	// mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
	// 	writeJSON(w, http.StatusOK, map[string]any{
	// 		"id": r.PathValue("id"),
	// 	})
	// })

	// mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	// 	_, _ = w.Write([]byte("ok"))
	// })

	mux.HandleFunc("GET /cfg/subjects", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, FromJSONFile("./config/nats-sub.json"))
	})

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 放到 goroutine 中运行，避免阻塞 main 函数继续走到 signal.NotifyContext
	go func() {
		log.Printf("http listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("http server error: %v", err)
		}
	}()

	return srv
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
