package main

import (
    "testing"
    "net/http/httptest"
)

func TestLookup(t *testing.T) {
    for _, c := range []struct{verb, path string; code int}{
        {"GET","/items/7",200},{"GET","/items/7",200},
        {"GET","/items/8",404},{"POST","/items/7",405},
    } {
        w := httptest.NewRecorder()
        lookup(w, httptest.NewRequest(c.verb, c.path, nil))
        if w.Code != c.code || (w.Code == 200 && w.Body.String()!=`{"id":7,"name":"Tea"}`) { t.Fatal(w) }
    }
}

func BenchmarkLookup(b *testing.B) {
    req := httptest.NewRequest("GET","/items/7",nil)
    b.ReportAllocs()
    for i:=0; i<b.N; i++ { lookup(httptest.NewRecorder(),req) }
}
