package api

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"

	"cloudphoto-service/internal/storage"
)

const albumPrefix = "albums/"

type album struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Server) addAlbum(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &req); err != nil {
		return err
	}
	if req.Name == "" {
		return badRequest("поле name обязательно")
	}

	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	if err := s.store.Put(r.Context(), s.cfg.MetaBucket, albumPrefix+id.String(), strings.NewReader(req.Name), ""); err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, album{id.String(), req.Name})
	return nil
}

func (s *Server) listAlbums(w http.ResponseWriter, r *http.Request) error {
	ids, err := s.store.ListIDs(r.Context(), s.cfg.MetaBucket, albumPrefix)
	if err != nil {
		return err
	}
	albums := make([]album, 0, len(ids)) // пустой список должен быть [], а не null
	for _, id := range ids {
		name, err := s.store.Get(r.Context(), s.cfg.MetaBucket, albumPrefix+id)
		if err != nil {
			return err
		}
		albums = append(albums, album{id, name})
	}
	sort.SliceStable(albums, func(i, j int) bool { return albums[i].Name < albums[j].Name })

	writeJSON(w, http.StatusOK, map[string]any{"albums": albums})
	return nil
}

func (s *Server) deleteAlbum(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if _, err := s.albumName(r.Context(), id); err != nil {
		return err
	}

	photoIDs, err := s.store.ListIDs(r.Context(), s.cfg.MetaBucket, photoMetaPrefix(id))
	if err != nil {
		return err
	}
	for _, photoID := range photoIDs {
		if err := s.removePhoto(r.Context(), id, photoID); err != nil {
			return err
		}
	}
	if err := s.store.Delete(r.Context(), s.cfg.MetaBucket, albumPrefix+id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// albumName возвращает имя альбома или 404, если альбома нет.
func (s *Server) albumName(ctx context.Context, id string) (string, error) {
	name, err := s.store.Get(ctx, s.cfg.MetaBucket, albumPrefix+id)
	if errors.Is(err, storage.ErrNotFound) {
		return "", errAlbumNotFound
	}
	return name, err
}
