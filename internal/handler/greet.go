package handler

import (
	"net/http"
	"response-formatter/internal/formatter"
)

// GreetHandler использует стратегию форматирования.
type GreetHandler struct {
	formatter formatter.ResponseFormatter
}

func NewGreetHandler(f formatter.ResponseFormatter) *GreetHandler {
	return &GreetHandler{formatter: f}
}

func (h *GreetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}

	data := map[string]interface{}{
		"message": "Hello, " + name + "!",
		"path":    r.URL.Path,
		"method":  r.Method,
	}

	body, err := h.formatter.Format(data)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", h.formatter.ContentType())
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}
