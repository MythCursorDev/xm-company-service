package events

import (
	"context"
	"log/slog"
)

type LoggingProducer struct {
	logger *slog.Logger
}

func NewLoggingProducer(logger *slog.Logger) *LoggingProducer {
	return &LoggingProducer{logger: logger}
}

func (p *LoggingProducer) Publish(ctx context.Context, event Event) error {
	p.logger.InfoContext(ctx, "event published",
		slog.String("event", event.Name),
		slog.String("company_id", event.Payload.ID),
		slog.String("company_name", event.Payload.Name),
		slog.Int("employees", event.Payload.Employees),
		slog.Bool("registered", event.Payload.Registered),
		slog.String("type", event.Payload.Type),
	)
	return nil
}
