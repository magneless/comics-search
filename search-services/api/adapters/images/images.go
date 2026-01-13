package images

import (
	"context"
	"log/slog"

	"comics-search/api/core"
	imagespb "comics-search/proto/images"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	log    *slog.Logger
	client imagespb.ImagesClient
	conn   *grpc.ClientConn
}

func NewClient(address string, log *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{
		client: imagespb.NewImagesClient(conn),
		log:    log,
		conn:   conn,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Get(ctx context.Context, id int) (core.ComicsImage, error) {
	reply, err := c.client.Get(ctx, &imagespb.GetRequest{Id: int64(id)})
	if err != nil {
		return core.ComicsImage{}, err
	}
	return core.ComicsImage{
		ID:    int(reply.GetId()),
		Image: reply.Image,
	}, nil
}
