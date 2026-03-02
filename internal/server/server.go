package server

import (
	"net/http"
	"response-formatter/internal/formatter"
	"response-formatter/internal/handler"
)

func Setup() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/greet", func(w http.ResponseWriter, r *http.Request) {
		format := r.URL.Query().Get("format")
		var f formatter.ResponseFormatter
		switch format {
		case "xml":
			f = &formatter.XMLFormatter{}
		case "html":
			f = &formatter.HTMLFormatter{}
		default:
			f = &formatter.JSONFormatter{}
		}
		h := handler.NewGreetHandler(f)
		h.ServeHTTP(w, r)
	})

	return mux
}
