// Package album управляет альбомами.
package album

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"cloudphoto/internal/photo"
	"cloudphoto/internal/storage"
)

const prefix = "albums/"

type Service struct {
	store      *storage.Storage
	metaBucket string
	photos     *photo.Service
}

func New(store *storage.Storage, metaBucket string, photos *photo.Service) *Service {
	return &Service{store: store, metaBucket: metaBucket, photos: photos}
}

func (s *Service) Add(ctx context.Context, name string) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return s.store.Put(ctx, s.metaBucket, prefix+id.String(), strings.NewReader(name), "")
}

func (s *Service) List(ctx context.Context) error {
	ids, err := s.store.ListIDs(ctx, s.metaBucket, prefix)
	if err != nil {
		return err
	}
	for _, id := range ids {
		name, err := s.store.Get(ctx, s.metaBucket, prefix+id)
		if err != nil {
			return err
		}
		fmt.Printf("%s\t%s\n", id, name)
	}
	return nil
}

// Delete удаляет сначала фотографии, потом сам альбом:
// если что-то прервётся, команду можно повторить.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.photos.DeleteAll(ctx, id); err != nil {
		return err
	}
	return s.store.Delete(ctx, s.metaBucket, prefix+id)
}
