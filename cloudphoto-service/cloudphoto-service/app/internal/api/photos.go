package api

import (
	"bytes"
	"context"
	"io"
	"mime"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/google/uuid"
)

const maxPhotoSize = 20 << 20 // 20 МБ

type photo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Link string `json:"link"`
}

func photoMetaPrefix(albumID string) string { return "photos/" + albumID + "/" }

func (s *Server) link(photoID string) string { return s.cfg.PublicBase + "/photos/" + photoID }

func (s *Server) addPhoto(w http.ResponseWriter, r *http.Request) error {
	albumID := r.PathValue("id")
	if _, err := s.albumName(r.Context(), albumID); err != nil {
		return err
	}

	var req struct {
		Photo string `json:"photo"`
		URL   string `json:"url"`
	}
	if err := readJSON(r, &req); err != nil {
		return err
	}
	if req.Photo == "" || req.URL == "" {
		return badRequest("поля photo и url обязательны")
	}
	if u, err := url.Parse(req.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return badRequest("некорректный url")
	}

	data, err := s.download(r.Context(), req.URL)
	if err != nil {
		return err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	// Сначала файл, потом метаданные: фото без записи в метаданных не видно в списках.
	if err := s.store.Put(r.Context(), s.cfg.PhotosBucket, "photos/"+id.String(), bytes.NewReader(data), "image/jpeg"); err != nil {
		return err
	}
	if err := s.store.Put(r.Context(), s.cfg.MetaBucket, photoMetaPrefix(albumID)+id.String(), strings.NewReader(req.Photo), ""); err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, photo{id.String(), req.Photo, s.link(id.String())})
	return nil
}

func (s *Server) listPhotos(w http.ResponseWriter, r *http.Request) error {
	albumID := r.PathValue("id")
	albumName, err := s.albumName(r.Context(), albumID)
	if err != nil {
		return err
	}

	ids, err := s.store.ListIDs(r.Context(), s.cfg.MetaBucket, photoMetaPrefix(albumID))
	if err != nil {
		return err
	}
	photos := make([]photo, 0, len(ids))
	for _, id := range ids {
		name, err := s.store.Get(r.Context(), s.cfg.MetaBucket, photoMetaPrefix(albumID)+id)
		if err != nil {
			return err
		}
		photos = append(photos, photo{id, name, s.link(id)})
	}
	sort.SliceStable(photos, func(i, j int) bool { return photos[i].Name < photos[j].Name })

	writeJSON(w, http.StatusOK, map[string]any{"id": albumID, "name": albumName, "photos": photos})
	return nil
}

func (s *Server) deletePhoto(w http.ResponseWriter, r *http.Request) error {
	albumID, photoID := r.PathValue("id"), r.PathValue("photo_id")
	if _, err := s.albumName(r.Context(), albumID); err != nil {
		return err
	}
	found, err := s.store.Exists(r.Context(), s.cfg.MetaBucket, photoMetaPrefix(albumID)+photoID)
	if err != nil {
		return err
	}
	if !found {
		return errPhotoNotFound
	}
	if err := s.removePhoto(r.Context(), albumID, photoID); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// removePhoto удаляет файл из публичного бакета и запись из приватного.
func (s *Server) removePhoto(ctx context.Context, albumID, photoID string) error {
	if err := s.store.Delete(ctx, s.cfg.PhotosBucket, "photos/"+photoID); err != nil {
		return err
	}
	return s.store.Delete(ctx, s.cfg.MetaBucket, photoMetaPrefix(albumID)+photoID)
}

// download скачивает JPEG по ссылке: 502 — не удалось скачать, 415 — это не JPEG.
func (s *Server) download(ctx context.Context, rawURL string) ([]byte, error) {
	badGateway := &apiError{http.StatusBadGateway, "BAD_GATEWAY", "Не удалось скачать изображение"}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, badRequest("некорректный url")
	}
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, badGateway
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, badGateway
	}

	if mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")); mediaType != "image/jpeg" {
		return nil, &apiError{http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "По url должно быть JPEG-изображение"}
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxPhotoSize+1))
	if err != nil {
		return nil, badGateway
	}
	if len(data) > maxPhotoSize {
		return nil, badRequest("изображение больше 20 МБ")
	}
	return data, nil
}
