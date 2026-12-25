package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/embedded"
	"go.opentelemetry.io/otel/trace/noop"
)

type passthroughNoopTracerProvider struct {
	embedded.TracerProvider
}

type passthroughNoopTracer struct {
	embedded.Tracer
}

var (
	_ trace.TracerProvider = passthroughNoopTracerProvider{}
	_ trace.Tracer         = passthroughNoopTracer{}
)

var (
	passthroughProvider trace.TracerProvider = passthroughNoopTracerProvider{}
	passthroughTracer   trace.Tracer         = passthroughNoopTracer{}
	recordingFallback   trace.Tracer         = noop.NewTracerProvider().Tracer("")
)

// NewNoopTracerProvider returns a no-op provider that avoids wrapping contexts
// unless it needs to isolate a recording parent span from OpenFGA span updates.
func NewNoopTracerProvider() trace.TracerProvider {
	return passthroughProvider
}

func (passthroughNoopTracerProvider) Tracer(string, ...trace.TracerOption) trace.Tracer {
	return passthroughTracer
}

func (passthroughNoopTracer) Start(
	ctx context.Context,
	name string,
	opts ...trace.SpanStartOption,
) (context.Context, trace.Span) {
	parent := trace.SpanFromContext(ctx)
	if parent.IsRecording() {
		return recordingFallback.Start(ctx, name, opts...)
	}

	parentSpanContext := parent.SpanContext()
	if !parentSpanContext.Equal(trace.SpanContext{}) {
		return ctx, parent
	}

	return ctx, noop.Span{}
}
