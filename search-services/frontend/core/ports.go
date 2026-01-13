package core

import "context"

type Backend interface {
	Search(ctx context.Context, limit, phrase string) (SearchResponse, error)
	GetImage(ctx context.Context, id int) (ComicsImage, error)
	Login(ctx context.Context, name, password string) (string, error)
	GetStats(ctx context.Context) (UpdateStats, error)
	GetStatus(ctx context.Context) (UpdateStatus, error)
	UpdateDB(ctx context.Context, token string) error
	ClearDB(ctx context.Context, token string) error
}
