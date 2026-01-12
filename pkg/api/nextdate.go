package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "20060102"

func normalizeDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if strings.TrimSpace(repeat) == "" {
		return "", errors.New("repeat is empty")
	}

	start, err := time.ParseInLocation(dateLayout, dstart, time.Local)
	if err != nil {
		return "", err
	}
	start = normalizeDate(start)
	now = normalizeDate(now)

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("repeat is empty")
	}

	switch parts[0] {
	case "y":
		if len(parts) != 1 {
			return "", errors.New("bad repeat format")
		}
		date := start.AddDate(1, 0, 0)
		for !date.After(now) {
			date = date.AddDate(1, 0, 0)
		}
		return date.Format(dateLayout), nil

	case "d":
		if len(parts) != 2 {
			return "", errors.New("bad repeat format")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", errors.New("bad interval")
		}
		date := start.AddDate(0, 0, interval)
		for !date.After(now) {
			date = date.AddDate(0, 0, interval)
		}
		return date.Format(dateLayout), nil

	default:
		return "", errors.New("unsupported repeat format")
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	if strings.TrimSpace(nowStr) == "" {
		now = time.Now()
	} else {
		t, err := time.ParseInLocation(dateLayout, nowStr, time.Local)
		if err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(err.Error()))
			return
		}
		now = t
	}

	res, err := NextDate(now, dateStr, repeat)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(err.Error()))
		return
	}
	_, _ = w.Write([]byte(res))
}
