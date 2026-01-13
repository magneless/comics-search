package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"comics-search/api/core"
)

func encodeReply(w io.Writer, reply any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(reply); err != nil {
		return fmt.Errorf("could not encode comics: %v", err)
	}
	return nil
}

type PingResponse struct {
	Replies map[string]string `json:"replies"`
}

// @Summary      Проверка доступности сервисов
// @Description  Проверяет состояние всех зависимых адаптеров (words, update, search)
// @Tags         system
// @Produce      json
// @Success      200 {object} PingResponse
// @Router       /api/ping [get]
func NewPingHandler(log *slog.Logger, pingers map[string]core.Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reply := PingResponse{
			Replies: make(map[string]string),
		}
		for name, pinger := range pingers {
			if err := pinger.Ping(r.Context()); err != nil {
				reply.Replies[name] = "unavailable"
				log.Error("one of services is not available", "service", name, "error", err)
				continue
			}
			reply.Replies[name] = "ok"
		}
		if err := encodeReply(w, reply); err != nil {
			log.Error("cannot encode reply", "error", err)
		}
	}
}

type LoginReq struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type Authenticator interface {
	Login(user, password string) (string, error)
}

// @Summary      Авторизация
// @Description  Получение JWT токена по логину и паролю
// @Tags         auth
// @Accept       json
// @Produce      plain
// @Param        input body LoginReq true "Данные пользователя"
// @Success      200 {string} string "JWT Token"
// @Failure      400 {string} string "Bad Request"
// @Failure      401 {string} string "Not authorized"
// @Router       /api/login [post]
func NewLoginHandler(log *slog.Logger, auth Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var loginReq LoginReq
		if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
			log.Error("decode request body problem", "error", err)
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		token, err := auth.Login(loginReq.Name, loginReq.Password)
		if err != nil {
			log.Error("Not authorized", "error", err)
			http.Error(w, "Not authorized", http.StatusUnauthorized)
			return
		}

		if _, err := w.Write([]byte(token)); err != nil {
			log.Error("Write token problem", "error", err)
		}
	}
}

// @Summary      Запустить обновление БД
// @Description  Запускает процесс парсинга и индексации новых комиксов. Требует авторизации.
// @Tags         database
// @Security     ApiKeyAuth
// @Success      200 "OK"
// @Success      202 {string} string "already exists"
// @Failure      401 {string} string "Unauthorized"
// @Failure      500 {string} string "Internal Server Error"
// @Router       /api/db/update [post]
func NewUpdateHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := updater.Update(r.Context()); err != nil {
			log.Error("error while update", "error", err)
			if errors.Is(err, core.ErrAlreadyExists) {
				http.Error(w, err.Error(), http.StatusAccepted)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

type UpdateStats struct {
	WordsTotal    int `json:"words_total"`
	WordsUnique   int `json:"words_unique"`
	ComicsFetched int `json:"comics_fetched"`
	ComicsTotal   int `json:"comics_total"`
}

// @Summary      Статистика базы данных
// @Description  Возвращает количество слов и комиксов в системе
// @Tags         database
// @Produce      json
// @Success      200 {object} UpdateStats
// @Failure      500 {string} string "Internal Server Error"
// @Router       /api/db/stats [get]
func NewUpdateStatsHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats, err := updater.Stats(r.Context())
		if err != nil {
			log.Error("error while stats", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		reply := UpdateStats{
			WordsTotal:    stats.WordsTotal,
			WordsUnique:   stats.WordsUnique,
			ComicsFetched: stats.ComicsFetched,
			ComicsTotal:   stats.ComicsTotal,
		}
		if err := encodeReply(w, reply); err != nil {
			log.Error("cannot encode reply", "error", err)
		}
	}
}

type UpdateStatus struct {
	Status string `json:"status"`
}

// @Summary      Статус обновления
// @Description  Проверяет, идет ли процесс обновления БД в данный момент
// @Tags         database
// @Produce      json
// @Success      200 {object} UpdateStatus
// @Failure      500 {string} string "Internal Server Error"
// @Router       /api/db/status [get]
func NewUpdateStatusHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status, err := updater.Status(r.Context())
		if err != nil {
			log.Error("error while status", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		reply := UpdateStatus{Status: string(status)}
		if err := encodeReply(w, reply); err != nil {
			log.Error("cannot encode reply", "error", err)
		}
	}
}

// @Summary      Очистить БД
// @Description  Удаляет все данные из индекса. Требует авторизации.
// @Tags         database
// @Security     ApiKeyAuth
// @Success      200 "OK"
// @Failure      401 {string} string "Unauthorized"
// @Failure      500 {string} string "Internal Server Error"
// @Router       /api/db [delete]
func NewDropHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := updater.Drop(r.Context()); err != nil {
			log.Error("error while drop", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

type Comics struct {
	ID    int    `json:"id"`
	URL   string `json:"url"`
	Score int    `json:"score"`
}

type ComicsReply struct {
	Comics []Comics `json:"comics"`
	Total  int      `json:"total"`
}

// @Summary      Поиск по фразе
// @Description  Выполняет текстовый поиск комиксов
// @Tags         search
// @Produce      json
// @Param        phrase query string true  "Поисковый запрос"
// @Param        limit  query int    false "Лимит результатов"
// @Success      200 {object} ComicsReply
// @Failure      400 {string} string "bad limit"
// @Failure      404 {string} string "no comics found"
// @Failure      500 {string} string "Internal Server Error"
// @Router       /api/search [get]
func NewSearchHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var limit int
		var err error
		limitStr := r.URL.Query().Get("limit")
		if limitStr != "" {
			limit, err = strconv.Atoi(limitStr)
			if err != nil {
				log.Error("wrong limit", "value", limitStr)
				http.Error(w, "bad limit", http.StatusBadRequest)
				return
			}
			if limit < 0 {
				log.Error("wrong limit", "value", limit)
				http.Error(w, "bad limit", http.StatusBadRequest)
				return
			}
		}
		phrase := r.URL.Query().Get("phrase")
		if phrase == "" {
			log.Error("no phrase")
			http.Error(w, "no phrase", http.StatusBadRequest)
			return
		}

		comics, err := searcher.Search(r.Context(), phrase, limit)
		if err != nil {
			if errors.Is(err, core.ErrNotFound) {
				http.Error(w, "no comics found", http.StatusNotFound)
				return
			}
			log.Error("error while seaching", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		reply := ComicsReply{
			Comics: make([]Comics, 0, len(comics)),
			Total:  len(comics),
		}
		for _, c := range comics {
			reply.Comics = append(reply.Comics, Comics{ID: c.ID, URL: c.URL, Score: c.Score})
		}

		if err := encodeReply(w, reply); err != nil {
			log.Error("cannot encode reply", "error", err)
		}
	}
}

// @Summary      Поиск через индекс
// @Description  Выполняет поиск комиксов с использованием инвертированного индекса
// @Tags         search
// @Produce      json
// @Param        phrase query string true  "Поисковый запрос"
// @Param        limit  query int    false "Лимит результатов"
// @Success      200 {object} ComicsReply
// @Failure      400 {string} string "bad limit"
// @Failure      404 {string} string "no comics found"
// @Failure      500 {string} string "Internal Server Error"
// @Router       /api/isearch [get]
func NewSearchIndexHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var limit int
		var err error
		limitStr := r.URL.Query().Get("limit")
		if limitStr != "" {
			limit, err = strconv.Atoi(limitStr)
			if err != nil {
				log.Error("wrong limit", "value", limitStr)
				http.Error(w, "bad limit", http.StatusBadRequest)
				return
			}
			if limit < 0 {
				log.Error("wrong limit", "value", limit)
				http.Error(w, "bad limit", http.StatusBadRequest)
				return
			}
		}
		phrase := r.URL.Query().Get("phrase")
		if phrase == "" {
			log.Error("no phrase")
			http.Error(w, "no phrase", http.StatusBadRequest)
			return
		}

		comics, err := searcher.SearchIndex(r.Context(), phrase, limit)
		if err != nil {
			if errors.Is(err, core.ErrNotFound) {
				http.Error(w, "no comics found", http.StatusNotFound)
				return
			}
			log.Error("error while seaching", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		reply := ComicsReply{
			Comics: make([]Comics, 0, len(comics)),
			Total:  len(comics),
		}
		for _, c := range comics {
			reply.Comics = append(reply.Comics, Comics{ID: c.ID, URL: c.URL, Score: c.Score})
		}

		if err := encodeReply(w, reply); err != nil {
			log.Error("cannot encode reply", "error", err)
		}
	}
}

type ComicsImageReply struct {
	ID    int    `json:"id"`
	Image []byte `json:"image"`
}

// @Summary      Получение изображения комикса
// @Description  Возвращает структуру с ID и байтами изображения по идентификатору комикса
// @Tags         images
// @Produce      json
// @Param        id   query int true "Идентификатор комикса"
// @Success      200  {object} ComicsImageReply
// @Failure      400  {string} string "bad id"
// @Failure      500  {string} string "internal error"
// @Router       /api/image [get]
func NewGetImageHandler(log *slog.Logger, imager core.Imager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil {
			log.Error("wrong id", "value", id)
			http.Error(w, "bad id", http.StatusBadRequest)
			return
		}

		comicsImage, err := imager.Get(r.Context(), id)
		if err != nil {
			log.Error("failed to get image", "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		reply := ComicsImageReply{
			ID:    comicsImage.ID,
			Image: comicsImage.Image,
		}

		if err := encodeReply(w, reply); err != nil {
			log.Error("cannot encode reply", "error", err)
		}
	}
}
