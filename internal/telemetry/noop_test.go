package telemetry

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestNoopTracerProviderStart(t *testing.T) {
	tracer := NewNoopTracerProvider().Tracer("test")

	t.Run("no_parent_span_returns_same_context", func(t *testing.T) {
		ctx := context.Background()

		gotCtx, span := tracer.Start(ctx, "span")

		require.Equal(t, ctx, gotCtx)
		require.False(t, span.IsRecording())
		require.False(t, span.SpanContext().IsValid())
	})

	t.Run("remote_parent_span_context_is_preserved", func(t *testing.T) {
		remote := trace.NewSpanContext(trace.SpanContextConfig{
			TraceID:    trace.TraceID{1},
			SpanID:     trace.SpanID{1},
			TraceFlags: trace.FlagsSampled,
			Remote:     true,
		})
		ctx := trace.ContextWithRemoteSpanContext(context.Background(), remote)

		gotCtx, span := tracer.Start(ctx, "span")

		require.Equal(t, ctx, gotCtx)
		require.True(t, remote.Equal(span.SpanContext()))
		require.False(t, span.IsRecording())
	})

	t.Run("sampled_out_parent_is_preserved", func(t *testing.T) {
		provider := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.NeverSample()))
		t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })
		ctx, parent := provider.Tracer("caller").Start(context.Background(), "caller")

		gotCtx, span := tracer.Start(ctx, "span")

		require.Equal(t, ctx, gotCtx)
		require.True(t, parent.SpanContext().Equal(span.SpanContext()))
		require.False(t, span.IsRecording())
	})

	t.Run("recording_parent_is_not_modified", func(t *testing.T) {
		recorder := tracetest.NewSpanRecorder()
		provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
		t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })
		ctx, parent := provider.Tracer("caller").Start(context.Background(), "caller")

		gotCtx, span := tracer.Start(ctx, "span")
		require.False(t, trace.SpanFromContext(gotCtx).IsRecording())
		require.True(t, parent.SpanContext().Equal(span.SpanContext()))

		span.SetAttributes(attribute.String("key", "value"))
		span.AddEvent("event")
		span.End()
		parent.End()

		ended := recorder.Ended()
		require.Len(t, ended, 1)
		require.Empty(t, ended[0].Attributes())
		require.Empty(t, ended[0].Events())
	})
}
