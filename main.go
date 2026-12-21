package main

import (
    "log"
    "net/http"
    "time"
)

var catalog = map[string][]byte{"/items/7": []byte(`{"id":7,"name":"Tea"}`)}

func lookup(w http.ResponseWriter, r *http.Request) {
    if r.Method != "GET" {
        w.Header().Set("Allow", "GET")
        http.Error(w, "method", 405)
        return
    }
    item, ok := catalog[r.URL.Path]
    if !ok {
        http.NotFound(w, r)
        return
    }
    w.Header().Set("Content-Type","application/json")
    w.Write(item)
}

func main() {
    server := http.Server{Addr:"127.0.0.1:8080", Handler:http.HandlerFunc(lookup),
        ReadHeaderTimeout:3*time.Second, WriteTimeout:5*time.Second}
    log.Fatal(server.ListenAndServe())
}
