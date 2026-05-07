package main

import (
	"log"
	"net/http"
	"os"

	"github.com/dxroot-x/tools-pdf/handler"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /static/", serveStatic)
	mux.HandleFunc("GET /", handler.Home)
	mux.HandleFunc("GET /merge", handler.MergePage)
	mux.HandleFunc("POST /merge", handler.Merge)
	mux.HandleFunc("GET /split", handler.SplitPage)
	mux.HandleFunc("POST /split", handler.Split)
	mux.HandleFunc("GET /compress", handler.CompressPage)
	mux.HandleFunc("POST /compress", handler.Compress)
	mux.HandleFunc("GET /rotate", handler.RotatePage)
	mux.HandleFunc("POST /rotate", handler.Rotate)
	mux.HandleFunc("GET /protect", handler.ProtectPage)
	mux.HandleFunc("POST /protect", handler.Protect)
	mux.HandleFunc("GET /unlock", handler.UnlockPage)
	mux.HandleFunc("POST /unlock", handler.Unlock)

	log.Printf("tools-pdf running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func serveStatic(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.StripPrefix("/static/", http.FileServer(http.Dir("static"))).ServeHTTP(w, r)
}
