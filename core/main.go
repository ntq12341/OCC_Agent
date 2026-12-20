package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/agenticopenai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "Không nạp được file .env.")
		os.Exit(1)
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Hãy đặt OPENAI_API_KEY trong .env hoặc trong PowerShell.")
		os.Exit(1)
	}

	ctx := context.Background()
	client, err := agenticopenai.NewResponsesModel(ctx, &agenticopenai.ResponsesConfig{
		APIKey: apiKey,
		Model:  os.Getenv("OPENAI_MODEL"),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Lỗi tạo client:", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	var history []*schema.AgenticMessage

	data, err := os.ReadFile("history.json")
	if err == nil {
		if err := json.Unmarshal(data, &history); err != nil {
			fmt.Fprintln(os.Stderr, "Lịch sử JSON không hợp lệ:", err)
			os.Exit(1)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "Lỗi đọc lịch sử:", err)
		os.Exit(1)
	}

	timeTool := &schema.ToolInfo{
		Name:        "get_local_time",
		Desc:        "Lấy giờ hiện tại trên máy. Dùng khi người dùng hỏi bây giờ là mấy giờ.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{}),
	}

	for {
		fmt.Print("Bạn: ")
		if !scanner.Scan() {
			break
		}

		question := strings.TrimSpace(scanner.Text())
		if question == "/exit" {
			break
		}
		if question == "" {
			continue
		}

		message := schema.UserAgenticMessage(question)
		messages := append(history, message)
		stream, err := client.Stream(ctx, messages, model.WithTools([]*schema.ToolInfo{timeTool}))
		if err != nil {
			fmt.Fprintln(os.Stderr, "Lỗi mở luồng:", err)
			continue
		}

		var answerText strings.Builder
		var parts []*schema.AgenticMessage
		completed := false

		for {
			part, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				completed = true
				break
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "\nLỗi đọc phản hồi:", err)
				break
			}
			if part == nil {
				continue
			}
			parts = append(parts, part)

			for _, block := range part.ContentBlocks {
				if block != nil && block.AssistantGenText != nil {
					answerText.WriteString(block.AssistantGenText.Text)
				}
			}
		}
		stream.Close()

		if !completed || len(parts) == 0 {
			continue
		}

		reply, err := schema.ConcatAgenticMessages(parts)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Lỗi ghép phản hồi:", err)
			continue
		}

		results, err := localTimeResults(reply)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Lỗi chạy tool:", err)
			continue
		}

		if len(results) > 0 {
			followUp := append(messages, reply)
			followUp = append(followUp, results...)

			finalReply, err := client.Generate(ctx, followUp)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Lỗi gửi kết quả tool:", err)
				continue
			}

			answerText.Reset()
			for _, block := range finalReply.ContentBlocks {
				if block != nil && block.AssistantGenText != nil {
					answerText.WriteString(block.AssistantGenText.Text)
				}
			}
		}

		if completed && answerText.Len() > 0 {
			fmt.Println("AI:", answerText.String())
			answer := &schema.AgenticMessage{
				Role: schema.AgenticRoleTypeAssistant,
				ContentBlocks: []*schema.ContentBlock{
					schema.NewContentBlock(&schema.AssistantGenText{
						Text: answerText.String(),
					}),
				},
			}
			history = append(messages, answer)
			if err := saveHistory(history); err != nil {
				fmt.Fprintln(os.Stderr, "Lỗi lưu lịch sử:", err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Lỗi đọc đầu vào:", err)
		os.Exit(1)
	}
}

func saveHistory(history []*schema.AgenticMessage) error {
	file, err := os.CreateTemp(".", ".history-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	writeErr := encoder.Encode(history)
	closeErr := file.Close()

	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}

	return os.Rename(file.Name(), "history.json")
}
