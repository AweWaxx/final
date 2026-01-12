package api

import (
	"net/http"
	"strconv"
	"strings"

	"final/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.FormValue("id"))
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": "id is required"})
		return
	}
	if _, err := strconv.ParseInt(id, 10, 64); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": "bad id"})
		return
	}

	t, err := db.GetTask(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, t)
}
