package api

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, date string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("правило повторения пустое")
	}

	start, err := time.Parse(dateFormat, date)
	if err != nil {
		return "", fmt.Errorf("неверный формат даты: %w", err)
	}

	parts := strings.SplitN(repeat, " ", 2)
	rule := parts[0]

	switch rule {
	case "y":
		next := start
		for {
			next = next.AddDate(1, 0, 0)
			if afterNow(next, now) {
				return next.Format(dateFormat), nil
			}
		}

	case "d":
		if len(parts) < 2 {
			return "", fmt.Errorf("не указан интервал в днях")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("неверный интервал в днях: %w", err)
		}
		if days <= 0 || days > 400 {
			return "", fmt.Errorf("недопустимый интервал в днях: %d", days)
		}
		next := start
		for {
			next = next.AddDate(0, 0, days)
			if afterNow(next, now) {
				return next.Format(dateFormat), nil
			}
		}

	default:
		return "", fmt.Errorf("неподдерживаемое правило: %s", rule)
	}
}

func afterNow(t, now time.Time) bool {
	ty, tm, td := t.Date()
	ny, nm, nd := now.Date()
	if ty != ny {
		return ty > ny
	}
	if tm != nm {
		return tm > nm
	}
	return td > nd
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	now, err := time.Parse(dateFormat, nowStr)
	if err != nil {
		http.Error(w, "неверный параметр now", http.StatusBadRequest)
		return
	}

	res, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := w.Write([]byte(res)); err != nil {
		log.Printf("nextdate write: %v", err)
	}
}
