package events

import (
	"context"
	"encoding/json"
	"log/slog"

	"comics-search/images/core"

	"github.com/nats-io/nats.go"
)

const (
	newComics   = "xkcd.db.new_comics"
	concurrency = 20
)

type Broker struct {
	connection   *nats.Conn
	subscription *nats.Subscription
	log          *slog.Logger
}

type comics struct {
	ID  int    `json:"id"`
	URL string `json:"url"`
}

func New(address string, imager core.Imager, log *slog.Logger) (*Broker, error) {
	nc, err := nats.Connect(address)
	if err != nil {
		return nil, err
	}
	log.Debug("connected to broker", "address", address)

	sem := make(chan struct{}, concurrency)
	sub, err := nc.Subscribe(newComics, func(msg *nats.Msg) {
		log.Debug("new comics event", "message", msg.Data)

		var com comics
		err := json.Unmarshal(msg.Data, &com)
		if err != nil {
			log.Error("unmarshal failed", "error", err)
			return
		}

		sem <- struct{}{}
		go func() {
			if err := imager.Save(context.Background(), com.URL, com.ID); err != nil {
				log.Error("save comics failed", "error", err)
			}
			<-sem
		}()
	})

	if err != nil {
		return nil, err
	}

	return &Broker{connection: nc, subscription: sub, log: log}, nil
}

func (b *Broker) Close() {
	if err := b.subscription.Unsubscribe(); err != nil {
		b.log.Error("could not unsubscribe", "error", err)
	}
	b.connection.Close()
}
