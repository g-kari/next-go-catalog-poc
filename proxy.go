package catalogproxy

import (
	"net/http"
	"next/go/proxy"
	"strings"
)

var Config = proxy.Config{Matcher: []proxy.Matcher{{Source: "/old/items/:path*"}}}

func Proxy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Catalog-Proxy", "go")
	if strings.HasPrefix(r.URL.Path, "/old/items/") {
		proxy.Rewrite(w, "/api/go/items/"+strings.TrimPrefix(r.URL.EscapedPath(), "/old/items/")+query(r))
		return
	}
	proxy.Next(w)
}

func query(r *http.Request) string {
	if r.URL.RawQuery == "" {
		return ""
	}
	return "?" + r.URL.RawQuery
}
