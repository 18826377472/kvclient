package main

import (
    "log"
    "net/http"
    "os"
    "time"

    "kvserver/internal/handlers"
    "kvserver/internal/kv"
)

func main() {
    store := kv.NewKVStore()

    mux := http.NewServeMux()
    setPath, setHandler := handlers.NewSetHandler(store)
    getPath, getHandler := handlers.NewGetHandler(store)
    mux.Handle(setPath, setHandler)
    mux.Handle(getPath, getHandler)

    // CORS 中间件包装
    handler := withCORS(mux)

    addr := ":8080"
    if v := os.Getenv("PORT"); v != "" {
        addr = ":" + v
    }
    srv := &http.Server{
        Addr:              addr,
        Handler:           handler,
        ReadHeaderTimeout: 5 * time.Second,
    }
    log.Printf("KV server listening on %s", addr)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server error: %v", err)
    }
}

func withCORS(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }
        next.ServeHTTP(w, r)
    })
}


