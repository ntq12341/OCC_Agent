package main

import (
	"context"
	"strconv"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

func getLocalTime() string {
	return time.Now().Format(time.RFC3339)
}

func newTimeTool() tool.InvokableTool {
	info := &schema.ToolInfo{
		Name: "get_local_time",
		Desc: "Lấy giờ hiện tại trên máy khi người dùng hỏi giờ.",
		ParamsOneOf: schema.NewParamsOneOfByParams(
			map[string]*schema.ParameterInfo{},
		),
	}

	return utils.NewTool(info, func(_ context.Context, _ struct{}) (string, error) {
		return getLocalTime(), nil
	})
}

func newCountTool() (tool.StreamableTool, error) {
	return utils.InferStreamTool(
		"count_to_three",
		"Đếm từ 1 đến 3, mỗi giây gửi một số.",
		func(ctx context.Context, _ struct{}) (*schema.StreamReader[string], error) {
			reader, writer := schema.Pipe[string](0)

			go func() {
				defer writer.Close()
				for n := 1; n <= 3; n++ {
					select {
					case <-ctx.Done():
						return
					case <-time.After(time.Second):
					}

					if closed := writer.Send(strconv.Itoa(n), nil); closed {
						return
					}
				}
			}()

			return reader, nil
		},
	)
}
