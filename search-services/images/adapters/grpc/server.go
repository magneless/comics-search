package grpc

import (
	"context"

	"comics-search/images/core"
	imagespb "comics-search/proto/images"
)

func NewServer(service core.Imager) *Server {
	return &Server{service: service}
}

type Server struct {
	imagespb.UnimplementedImagesServer
	service core.Imager
}

func (s *Server) Get(ctx context.Context, in *imagespb.GetRequest) (*imagespb.GetResponse, error) {
	comics, err := s.service.Get(ctx, int(in.Id))
	if err != nil {
		return nil, err
	}
	return &imagespb.GetResponse{
		Id:    int64(comics.ID),
		Image: comics.Image,
	}, nil
}
