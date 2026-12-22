package main

import (
	"context"
	"errors"
	"io"
	"log"
	"time"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

type turnTraceKey struct{}
type callTraceKey struct{}

type turnTrace struct {
	sessionID string
	turnID    string
}

func traceComponent(info *callbacks.RunInfo) bool {
	return info != nil && (info.Component == components.ComponentOfAgenticModel ||
		info.Component == components.ComponentOfTool)
}

func newTraceHandler(logger *log.Logger) callbacks.Handler {
	record := func(ctx context.Context, info *callbacks.RunInfo, usage *model.TokenUsage, err error) {
		start, ok := ctx.Value(callTraceKey{}).(time.Time)
		if !ok || !traceComponent(info) {
			return
		}
		turn, ok := ctx.Value(turnTraceKey{}).(turnTrace)
		if !ok {
			return
		}

		tokens := -1
		if usage != nil {
			tokens = usage.TotalTokens
		}
		logger.Printf("session=%s turn=%s component=%s name=%q duration=%s tokens=%d error_type=%T",
			turn.sessionID, turn.turnID, info.Component, info.Name,
			time.Since(start).Round(time.Millisecond), tokens, err)
	}

	tokenUsage := func(out callbacks.CallbackOutput) *model.TokenUsage {
		if result, ok := out.(*model.AgenticCallbackOutput); ok && result != nil {
			return result.TokenUsage
		}
		return nil
	}

	return callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, _ callbacks.CallbackInput) context.Context {
			if traceComponent(info) {
				return context.WithValue(ctx, callTraceKey{}, time.Now())
			}
			return ctx
		}).
		OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, out callbacks.CallbackOutput) context.Context {
			record(ctx, info, tokenUsage(out), nil)
			return ctx
		}).
		OnErrorFn(func(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
			record(ctx, info, nil, err)
			return ctx
		}).
		OnEndWithStreamOutputFn(func(ctx context.Context, info *callbacks.RunInfo, reader *schema.StreamReader[callbacks.CallbackOutput]) context.Context {
			if !traceComponent(info) {
				reader.Close()
				return ctx
			}
			go func() {
				defer reader.Close()
				var usage *model.TokenUsage
				for {
					out, err := reader.Recv()
					if errors.Is(err, io.EOF) {
						record(ctx, info, usage, nil)
						return
					}
					if err != nil {
						record(ctx, info, usage, err)
						return
					}
					if current := tokenUsage(out); current != nil {
						usage = current
					}
				}
			}()
			return ctx
		}).
		Build()
}
