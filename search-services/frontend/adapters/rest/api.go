package rest

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"comics-search/frontend/core"
)

func NewSearchHandler(log *slog.Logger, backend core.Backend) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		phrase := r.URL.Query().Get("phrase")
		limit := r.URL.Query().Get("limit")

		resp, err := backend.Search(r.Context(), limit, phrase)
		if err != nil {
			log.Error("search execution failed", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Error("failed to encode response", "error", err)
		}
	}
}

func NewImageHandler(log *slog.Logger, backend core.Backend) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		imgResp, err := backend.GetImage(r.Context(), id)
		if err != nil {
			log.Error("failed to get image", "id", id, "error", err)
			http.Error(w, "failed to get image", http.StatusInternalServerError)
			return
		}

		if len(imgResp.Image) == 0 {
			http.NotFound(w, r)
			return
		}

		contentType := http.DetectContentType(imgResp.Image)
		w.Header().Set("Content-Type", contentType)

		if _, err := w.Write(imgResp.Image); err != nil {
			log.Error("failed to write", "error", err)
		}
	}
}

func NewLoginHandler(log *slog.Logger, backend core.Backend) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var creds core.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		token, err := backend.Login(r.Context(), creds.Name, creds.Password)
		if err != nil {
			log.Error("login failed", "error", err)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"token": token}); err != nil {
			log.Error("failed to encode response", "error", err)
		}
	}
}

func NewStatsHandler(log *slog.Logger, backend core.Backend) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats, err := backend.GetStats(r.Context())
		if err != nil {
			log.Error("failed to get stats", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(stats); err != nil {
			log.Error("failed to encode response", "error", err)
		}
	}
}

func NewDBUpdateHandler(log *slog.Logger, backend core.Backend) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		err := backend.UpdateDB(r.Context(), token)
		if err != nil {
			log.Error("update db failed", "error", err)
			http.Error(w, "update failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"status":"ok"}`)); err != nil {
			log.Error("failed to write", "error", err)
		}
	}
}

func NewDBClearHandler(log *slog.Logger, backend core.Backend) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		err := backend.ClearDB(r.Context(), token)
		if err != nil {
			log.Error("clear db failed", "error", err)
			http.Error(w, "clear failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"status":"ok"}`)); err != nil {
			log.Error("failed to write", "error", err)
		}
	}
}
