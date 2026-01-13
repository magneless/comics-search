package core

import "context"

type Imager interface {
	Save(ctx context.Context, url string, id int) error
	Get(ctx context.Context, id int) (Comics, error)
}

type DB interface {
	Save(ctx context.Context, id int, image []byte) error
	Get(ctx context.Context, id int) ([]byte, error)
}

type Downloader interface {
	Download(ctx context.Context, url string) ([]byte, error)
}
