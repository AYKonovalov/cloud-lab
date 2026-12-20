// Package cli разбирает аргументы и запускает команды.
package cli

import (
	"context"
	"fmt"
	"strings"

	"cloudphoto/internal/album"
	"cloudphoto/internal/config"
	"cloudphoto/internal/photo"
	"cloudphoto/internal/storage"
)

type services struct {
	albums *album.Service
	photos *photo.Service
}

type command struct {
	flag string
	args []string
	help string
	run  func(ctx context.Context, s services, args []string) error
}

var commands = []command{
	{"--add-album", []string{"<имя>"}, "создать альбом",
		func(ctx context.Context, s services, a []string) error { return s.albums.Add(ctx, a[0]) }},
	{"--list-albums", nil, "список альбомов",
		func(ctx context.Context, s services, _ []string) error { return s.albums.List(ctx) }},
	{"--add-photo", []string{"<id_альбома>", "<имя_фото>", "<путь>"}, "добавить фотографию",
		func(ctx context.Context, s services, a []string) error { return s.photos.Add(ctx, a[0], a[1], a[2]) }},
	{"--list-photos", []string{"<id_альбома>"}, "список фотографий альбома",
		func(ctx context.Context, s services, a []string) error { return s.photos.List(ctx, a[0]) }},
	{"--delete-photo", []string{"<id_альбома>", "<id_фотографии>"}, "удалить фотографию",
		func(ctx context.Context, s services, a []string) error { return s.photos.Delete(ctx, a[0], a[1]) }},
	{"--delete-album", []string{"<id_альбома>"}, "удалить альбом с фотографиями",
		func(ctx context.Context, s services, a []string) error { return s.albums.Delete(ctx, a[0]) }},
}

func Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("не указана команда, см. --help")
	}
	if args[0] == "--help" && len(args) == 1 {
		printHelp()
		return nil
	}

	for _, cmd := range commands {
		if cmd.flag != args[0] {
			continue
		}
		if len(args)-1 != len(cmd.args) {
			return fmt.Errorf("использование: cloudphoto %s %s", cmd.flag, strings.Join(cmd.args, " "))
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		store := storage.New(cfg)
		photos := photo.New(store, cfg)
		albums := album.New(store, cfg.MetaBucket, photos)
		return cmd.run(ctx, services{albums, photos}, args[1:])
	}
	return fmt.Errorf("неизвестная команда %s, см. --help", args[0])
}

func printHelp() {
	fmt.Println("Использование: cloudphoto <команда> [аргументы]")
	fmt.Println()
	for _, cmd := range commands {
		fmt.Printf("  %s %s\n      %s\n", cmd.flag, strings.Join(cmd.args, " "), cmd.help)
	}
	fmt.Println("  --help\n      эта справка")
}
