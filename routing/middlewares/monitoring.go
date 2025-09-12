package middlewares

import (
	default_context "context"
	"fmt"
	"time"

	"base/modules/context"
	"base/modules/monitoring"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const (
	CorrelationIDKey = "correlation_id"
	TraceIDKey       = "trace_id"
	SpanIDKey        = "span_id"
)


func MonitoringMiddleware() func(ctx *context.ApiContext) {
	return func(ctx *context.ApiContext) {
		start := time.Now()

		correlationID := uuid.New().String()
		ctx.Set(CorrelationIDKey, correlationID)

		spanCtx, span := monitoring.GetTracer().Start(
			ctx.Request.Context(),
			"http.request",
			trace.WithAttributes(
				attribute.String("http.method", ctx.Request.Method),
				attribute.String("http.url", ctx.Request.URL.Path),
				attribute.String("http.user_agent", ctx.Request.UserAgent()),
				attribute.String("correlation_id", correlationID),
			),
		)
		defer span.End()


		ctx.Request = ctx.Request.WithContext(spanCtx)


		ctx.Header("X-Correlation-ID", correlationID)
		ctx.Header("X-Trace-ID", span.SpanContext().TraceID().String())
		ctx.Header("X-Span-ID", span.SpanContext().SpanID().String())

		logger := monitoring.GetLogger()
		logger.Info().
			Str("correlation_id", correlationID).
			Str("method", ctx.Request.Method).
			Str("path", ctx.Request.URL.Path).
			Str("user_agent", ctx.Request.UserAgent()).
			Str("remote_addr", ctx.ClientIP()).
			Str("trace_id", span.SpanContext().TraceID().String()).
			Msg("HTTP request started")

		ctx.Next()

		duration := time.Since(start)

		status := ctx.Writer.Status()
		monitoring.IncrementHTTPRequests(ctx.Request.Method, ctx.Request.URL.Path, fmt.Sprintf("%d", status))
		monitoring.ObserveHTTPRequestDuration(ctx.Request.Method, ctx.Request.URL.Path, duration)

		span.SetAttributes(
			attribute.Int("http.status_code", status),
			attribute.Int64("http.response_size", int64(ctx.Writer.Size())),
			attribute.Int64("http.request_duration_ms", duration.Milliseconds()),
		)

		var logEvent *zerolog.Event
		if status >= 500 {
			logEvent = logger.Error()
		} else if status >= 400 {
			logEvent = logger.Warn()
		} else {
			logEvent = logger.Info()
		}

		logEvent.
			Str("correlation_id", correlationID).
			Str("method", ctx.Request.Method).
			Str("path", ctx.Request.URL.Path).
			Int("status", status).
			Int("response_size", ctx.Writer.Size()).
			Dur("duration", duration).
			Str("trace_id", span.SpanContext().TraceID().String()).
			Msg("HTTP request completed")
	}
}


func GetCorrelationID(ctx *context.ApiContext) string {
	if id, exists := ctx.Get(CorrelationIDKey); exists {
		if str, ok := id.(string); ok {
			return str
		}
	}
	return ""
}


func GetTraceContext(ctx *context.ApiContext) default_context.Context {
	return ctx.Request.Context()
}


func LogWithContext(ctx *context.ApiContext) zerolog.Logger {
	correlationID := GetCorrelationID(ctx)
	if correlationID != "" {
		return monitoring.GetLogger().With().Str("correlation_id", correlationID).Logger()
	}
	return monitoring.GetLogger()
}


func SpanFromContext(ctx *context.ApiContext, name string, opts ...trace.SpanStartOption) (default_context.Context, trace.Span) {
	return monitoring.GetTracer().Start(GetTraceContext(ctx), name, opts...)
}
