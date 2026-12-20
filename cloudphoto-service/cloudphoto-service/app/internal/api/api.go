// Package api — HTTP-обработчики сервиса.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"cloudphoto-service/internal/config"
	"cloudphoto-service/internal/storage"
)

type Server struct {
	store *storage.Storage
	cfg   config.Config
	http  *http.Client // для скачивания изображений
}

func New(store *storage.Storage, cfg config.Config) http.Handler {
	s := &Server{store: store, cfg: cfg, http: &http.Client{Timeout: 20 * time.Second}}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /albums", handle(s.addAlbum))
	mux.HandleFunc("GET /albums", handle(s.listAlbums))
	mux.HandleFunc("DELETE /albums/{id}", handle(s.deleteAlbum))
	mux.HandleFunc("POST /albums/{id}/photos", handle(s.addPhoto))
	mux.HandleFunc("GET /albums/{id}/photos", handle(s.listPhotos))
	mux.HandleFunc("DELETE /albums/{id}/photos/{photo_id}", handle(s.deletePhoto))
	return mux
}

// apiError — ошибка с HTTP-статусом; всё остальное превращается в 500.
type apiError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *apiError) Error() string { return e.Message }

var (
	errAlbumNotFound = &apiError{http.StatusNotFound, "NOT_FOUND", "Альбом не найден"}
	errPhotoNotFound = &apiError{http.StatusNotFound, "NOT_FOUND", "Фотография не найдена"}
)

func badRequest(msg string) error {
	return &apiError{http.StatusBadRequest, "BAD_REQUEST", msg}
}

// handle превращает возвращённую ошибку в JSON-ответ.
func handle(fn func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := fn(w, r)
		if err == nil {
			return
		}
		var apiErr *apiError
		if !errors.As(err, &apiErr) {
			log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
			apiErr = &apiError{http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка"}
		}
		writeJSON(w, apiErr.Status, map[string]any{"error": apiErr})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func readJSON(r *http.Request, dst any) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return badRequest("некорректный JSON")
	}
	return nil
}
