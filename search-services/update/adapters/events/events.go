package events

import (
	"encoding/json"
	"log/slog"

	"github.com/nats-io/nats.go"
)

const (
	updateTopic = "xkcd.db.updated"
	newComics   = "xkcd.db.new_comics"
)

type Broker struct {
	connection *nats.Conn
	log        *slog.Logger
}

func New(address string, log *slog.Logger) (*Broker, error) {
	nc, err := nats.Connect(address)
	if err != nil {
		return nil, err
	}
	log.Debug("connected to broker", "address", address)
	return &Broker{connection: nc, log: log}, nil
}

func (b *Broker) Close() {
	b.connection.Close()
}

func (b *Broker) NotifyDbUpdated() error {
	return b.connection.Publish(updateTopic, []byte("XKCD DB has been updated"))
}

func (b *Broker) NotifyDbCleaned() error {
	return b.connection.Publish(updateTopic, []byte("XKCD DB has been cleaned"))
}

type comics struct {
	ID  int
	URL string
}

func (b *Broker) NotifyNewComics(id int, url string) error {
	data, err := json.Marshal(comics{ID: id, URL: url})
	if err != nil {
		return err
	}
	return b.connection.Publish(newComics, data)
}
