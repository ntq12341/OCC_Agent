package main

import (
	"context"
	"errors"
	"io"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type toolErrorMiddleware struct {
	adk.TypedBaseChatModelAgentMiddleware[Message]
}

func toolErrorResult(ctx context.Context, err error) (string, error) {
	if _, interrupted := compose.ExtractInterruptInfo(err); interrupted {
		return "", err
	}
	if ctx.Err() != nil || errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, adk.ErrStreamCanceled) {
		return "", err
	}
	return "[tool error] " + err.Error(), nil
}

func (toolErrorMiddleware) WrapInvokableToolCall(
	_ context.Context, next adk.InvokableToolCallEndpoint, _ *adk.ToolContext,
) (adk.InvokableToolCallEndpoint, error) {
	// Trả hàm bọc cho Eino. Thân hàm chạy khi Eino thực hiện lời gọi tool.
	return func(ctx context.Context, args string, opts ...tool.Option) (string, error) {
		// next là hàm Eino giao cho middleware bọc. args chứa JSON đối số.
		// opts... chuyển từng phần tử của slice opts thành đối số cho next.
		out, err := next(ctx, args, opts...)
		if err != nil {
			return toolErrorResult(ctx, err)
		}
		return out, nil
	}, nil // Đã tạo hàm bọc thành công.
}

func (toolErrorMiddleware) WrapStreamableToolCall(
	_ context.Context, next adk.StreamableToolCallEndpoint, _ *adk.ToolContext,
) (adk.StreamableToolCallEndpoint, error) {
	return func(ctx context.Context, args string, opts ...tool.Option) (*schema.StreamReader[string], error) {
		source, err := next(ctx, args, opts...)
		if err != nil {
			text, fatal := toolErrorResult(ctx, err)
			if fatal != nil {
				return nil, fatal
			}
			// Bộ đệm một phần cho phép ghi thông báo trước khi Eino nhận reader.
			reader, writer := schema.Pipe[string](1)
			writer.Send(text, nil)
			writer.Close()
			return reader, nil
		}

		// Chuyển tiếp từng phần từ reader của tool sang reader trả cho Eino.
		reader, writer := schema.Pipe[string](0)
		go func() {
			defer writer.Close()
			defer source.Close()
			for {
				chunk, err := source.Recv()
				if errors.Is(err, io.EOF) {
					return
				}
				if err != nil {
					// Gửi thông báo dưới dạng kết quả tool hoặc truyền lỗi gốc.
					text, fatal := toolErrorResult(ctx, err)
					writer.Send(text, fatal)
					return
				}
				if writer.Send(chunk, nil) { // true khi bên đọc đã đóng luồng.
					return
				}
			}
		}()
		return reader, nil
	}, nil
}
