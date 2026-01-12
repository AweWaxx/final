package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"final/pkg/db"
)

func checkDate(task *db.Task) error {
	now := normalizeDate(time.Now())
	todayStr := now.Format(dateLayout)

	if strings.TrimSpace(task.Date) == "" {
		task.Date = todayStr
	}

	t, err := time.ParseInLocation(dateLayout, task.Date, time.Local)
	if err != nil {
		return err
	}
	t = normalizeDate(t)

	var next string
	if strings.TrimSpace(task.Repeat) != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if t.Before(now) {
		if strings.TrimSpace(task.Repeat) == "" {
			task.Date = todayStr
		} else {
			task.Date = next
		}
	}

	return nil
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": "title is required"})
		return
	}

	if err := checkDate(&task); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]any{"id": strconv.FormatInt(id, 10)})
}
