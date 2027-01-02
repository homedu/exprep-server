package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	. "github.com/homedu/exprep/exprep-server/utils"
)

func startUploadServer(addr string) *http.Server {
	mux := http.NewServeMux()

	getUploadsHandler, err := mkGetUploadsHandler("./uploads/")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("GET /download/", getUploadsHandler)

	IP := GetLocalIP()
	postUploadHandler, err := mkPostUploadHandler("./uploads/", fmt.Sprintf("http://%s:8082/download", IP), 100<<20) // 上限 100MB，传 0 表示不限制
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("POST /api/upload/image", postUploadHandler)
	mux.Handle("POST /api/upload/video", postUploadHandler)

	srv := &http.Server{
		Addr:         addr,
		Handler:      WithCORS(mux),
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
