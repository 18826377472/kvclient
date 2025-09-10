package handlers

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "kvserver/internal/kv"
)

func TestSetAndGetHandlers(t *testing.T) {
    store := kv.NewKVStore()
    mux := http.NewServeMux()
    setPath, setHandler := NewSetHandler(store)
    getPath, getHandler := NewGetHandler(store)
    mux.Handle(setPath, setHandler)
    mux.Handle(getPath, getHandler)

    srv := httptest.NewServer(mux)
    defer srv.Close()

    // Set
    setReq := SetRequest{Key: "a", Value: "1"}
    body, _ := json.Marshal(setReq)
    req, _ := http.NewRequest(http.MethodPost, srv.URL+setPath, bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Connect-Protocol-Version", "1")
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        t.Fatalf("set request failed: %v", err)
    }
    if resp.StatusCode != http.StatusOK {
        t.Fatalf("set status=%d", resp.StatusCode)
    }

    // Get
    getReq := GetRequest{Key: "a"}
    body2, _ := json.Marshal(getReq)
    req2, _ := http.NewRequest(http.MethodPost, srv.URL+getPath, bytes.NewReader(body2))
    req2.Header.Set("Content-Type", "application/json")
    req2.Header.Set("Connect-Protocol-Version", "1")
    resp2, err := http.DefaultClient.Do(req2)
    if err != nil {
        t.Fatalf("get request failed: %v", err)
    }
    if resp2.StatusCode != http.StatusOK {
        t.Fatalf("get status=%d", resp2.StatusCode)
    }
}


