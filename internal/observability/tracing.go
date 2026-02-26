package observability

import (
	"context"

	"github.com/rs/zerolog/log"
)

// Span is a mock OpenTelemetry span
type Span struct {
	Name string
}

func (s *Span) End() {
	log.Debug().Str("span", s.Name).Msg("Span ended")
}

// StartSpan mocks starting an OpenTelemetry span
func StartSpan(ctx context.Context, name string) (context.Context, *Span) {
	log.Debug().Str("span", name).Msg("Span started")
	return ctx, &Span{Name: name}
}
