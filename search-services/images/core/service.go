package core

import (
	"context"
	"log/slog"
)

type Service struct {
	log        *slog.Logger
	db         DB
	downloader Downloader
}

func NewService(log *slog.Logger, db DB, downloader Downloader) *Service {
	return &Service{
		log:        log,
		db:         db,
		downloader: downloader,
	}
}

func (s *Service) Save(ctx context.Context, url string, id int) error {
	image, err := s.downloader.Download(ctx, url)
	if err != nil {
		s.log.Error("Failed to download image", "error", err)
		return err
	}
	if err := s.db.Save(ctx, id, image); err != nil {
		s.log.Error("Failed to save image", "error", err)
		return err
	}
	return nil
}

func (s *Service) Get(ctx context.Context, id int) (Comics, error) {
	image, err := s.db.Get(ctx, id)
	if err != nil {
		s.log.Error("Failed to get image from db", "error", err)
		return Comics{}, err
	}
	return Comics{
		ID:    id,
		Image: image,
	}, nil
}
