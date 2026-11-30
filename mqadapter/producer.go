package mqadapter

import (
	"context"
	"fmt"

	mq "github.com/andywang2011/go-mq"
	"github.com/andywang2011/go-nsq"
)

// nsqPublisher is the subset of nsq.Producer used by the adapter.
type nsqPublisher interface {
	Publish(topic string, body []byte) error
	Stop()
}

// Producer adapts nsq.Producer to mq.Producer (Publish → Publish).
type Producer struct {
	inner nsqPublisher
}

// NewProducer wraps an nsq.Producer as mq.Producer.
// It returns nil when p is nil.
func NewProducer(p nsq.Producer) *Producer {
	if p == nil {
		return nil
	}
	return &Producer{inner: p}
}

// Publish checks ctx then publishes msg.Body to msg.Topic.
func (p *Producer) Publish(ctx context.Context, msg mq.Message) error {
	if p == nil || p.inner == nil {
		return fmt.Errorf("nsq mqadapter: producer is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return p.inner.Publish(msg.Topic, msg.Body)
}

// Close stops the underlying NSQ producer.
func (p *Producer) Close() error {
	if p == nil || p.inner == nil {
		return nil
	}
	p.inner.Stop()
	return nil
}

var _ mq.Producer = (*Producer)(nil)
