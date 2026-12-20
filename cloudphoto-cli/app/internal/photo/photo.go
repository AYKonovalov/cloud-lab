// Package photo управляет фотографиями в альбомах.
package photo

import (
	"context"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"cloudphoto/internal/config"
	"cloudphoto/internal/storage"
)

type Service struct {
	store *storage.Storage
	cfg   config.Config
}

func New(store *storage.Storage, cfg config.Config) *Service {
	return &Service{store: store, cfg: cfg}
}

func (s *Service) Add(ctx context.Context, albumID, name, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s не является файлом", path)
	}
	if err := s.checkAlbum(ctx, albumID); err != nil {
		return err
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	// Content-Type нужен, чтобы браузер показывал фото по ссылке, а не скачивал.
	contentType := mime.TypeByExtension(filepath.Ext(path))
	if err := s.store.Put(ctx, s.cfg.PhotosBucket, publicKey(id.String()), file, contentType); err != nil {
		return err
	}
	return s.store.Put(ctx, s.cfg.MetaBucket, metaPrefix(albumID)+id.String(), strings.NewReader(name), "")
}

func (s *Service) List(ctx context.Context, albumID string) error {
	if err := s.checkAlbum(ctx, albumID); err != nil {
		return err
	}
	ids, err := s.store.ListIDs(ctx, s.cfg.MetaBucket, metaPrefix(albumID))
	if err != nil {
		return err
	}
	for _, id := range ids {
		name, err := s.store.Get(ctx, s.cfg.MetaBucket, metaPrefix(albumID)+id)
		if err != nil {
			return err
		}
		fmt.Printf("%s\t%s\thttps://%s/%s\n", id, name, s.cfg.PhotosBucket, publicKey(id))
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, albumID, photoID string) error {
	if err := s.checkAlbum(ctx, albumID); err != nil {
		return err
	}
	key := metaPrefix(albumID) + photoID
	found, err := s.store.Exists(ctx, s.cfg.MetaBucket, key)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("фотография %s не найдена", photoID)
	}
	if err := s.store.Delete(ctx, s.cfg.MetaBucket, key); err != nil {
		return err
	}
	return s.store.Delete(ctx, s.cfg.PhotosBucket, publicKey(photoID))
}

// DeleteAll удаляет все фотографии альбома.
func (s *Service) DeleteAll(ctx context.Context, albumID string) error {
	if err := s.checkAlbum(ctx, albumID); err != nil {
		return err
	}
	ids, err := s.store.ListIDs(ctx, s.cfg.MetaBucket, metaPrefix(albumID))
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.store.Delete(ctx, s.cfg.PhotosBucket, publicKey(id)); err != nil {
			return err
		}
		if err := s.store.Delete(ctx, s.cfg.MetaBucket, metaPrefix(albumID)+id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) checkAlbum(ctx context.Context, albumID string) error {
	found, err := s.store.Exists(ctx, s.cfg.MetaBucket, "albums/"+albumID)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("альбом %s не найден", albumID)
	}
	return nil
}

func publicKey(photoID string) string { return "photos/" + photoID }

func metaPrefix(albumID string) string { return "photos/" + albumID + "/" }
