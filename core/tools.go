package main

import (
	"fmt"
	"time"

	"github.com/cloudwego/eino/schema"
)

func getLocalTime() string {
	return time.Now().Format(time.RFC3339)
}

func localTimeResults(reply *schema.AgenticMessage) ([]*schema.AgenticMessage, error) {
	var results []*schema.AgenticMessage

	for _, block := range reply.ContentBlocks {
		if block == nil || block.FunctionToolCall == nil {
			continue
		}

		call := block.FunctionToolCall
		if call.Name != "get_local_time" || call.CallID == "" {
			return nil, fmt.Errorf("yêu cầu gọi tool không hợp lệ: %q", call.Name)
		}

		result := &schema.FunctionToolResult{
			CallID: call.CallID,
			Name:   call.Name,
			Content: []*schema.FunctionToolResultContentBlock{
				{
					Type: schema.FunctionToolResultContentBlockTypeText,
					Text: &schema.UserInputText{Text: getLocalTime()},
				},
			},
		}

		results = append(results, &schema.AgenticMessage{
			Role:          schema.AgenticRoleTypeUser,
			ContentBlocks: []*schema.ContentBlock{schema.NewContentBlock(result)},
		})
	}

	return results, nil
}
