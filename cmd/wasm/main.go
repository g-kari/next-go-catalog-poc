package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"syscall/js"

	catalogproxy "example.com/next-go-catalog-poc"
	items "example.com/next-go-catalog-poc/generated/items"
)

type input struct {
	Kind   string
	Method string
	URL    string
	ID     string
}

type output struct {
	Status  int         `json:"status"`
	Headers [][2]string `json:"headers"`
	Body    string      `json:"body"`
}

func run(_ js.Value, args []js.Value) (result any) {
	defer func() {
		if recover() != nil {
			result = "{\"status\":500,\"headers\":[],\"body\":\"WASM dispatch failed\"}"
		}
	}()
	var i input
	if len(args) != 1 || json.Unmarshal([]byte(args[0].String()), &i) != nil {
		return "{\"status\":500,\"headers\":[],\"body\":\"Invalid ABI\"}"
	}
	r, e := http.NewRequest(i.Method, i.URL, nil)
	if e != nil {
		return "{\"status\":400,\"headers\":[],\"body\":\"Invalid URL\"}"
	}
	w := httptest.NewRecorder()
	if i.Kind == "proxy" {
		catalogproxy.Proxy(w, r)
	} else if i.Kind == "items" {
		r.SetPathValue("id", i.ID)
		switch i.Method {
		case "GET", "HEAD":
			items.GET(w, r)
		case "OPTIONS":
			w.Header().Set("Allow", "GET, HEAD, OPTIONS")
			w.WriteHeader(http.StatusNoContent)
		default:
			w.Header().Set("Allow", "GET, HEAD, OPTIONS")
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	} else {
		http.NotFound(w, r)
	}
	out := output{Status: w.Code, Headers: [][2]string{}, Body: w.Body.String()}
	rs := w.Result()
	keys := make([]string, 0, len(rs.Header))
	for k := range rs.Header {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, value := range rs.Header[k] {
			out.Headers = append(out.Headers, [2]string{strings.ToLower(k), value})
		}
	}
	x, _ := json.Marshal(out)
	return string(x)
}

func main() {
	fn := js.FuncOf(run)
	defer fn.Release()
	// Isolate lifetime: the demo intentionally has no Go I/O, background work or timers.
	js.Global().Set("__catalogGoCall", fn)
	select {}
}
