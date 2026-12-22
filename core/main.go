package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"path/filepath"

	"github.com/cloudwego/eino-examples/quickstart/chatwitheino/msgops"
	"github.com/cloudwego/eino-ext/components/model/agenticopenai"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"

	localbk "github.com/cloudwego/eino-ext/adk/backend/local"
	"github.com/cloudwego/eino/adk/prebuilt/deep"
	"github.com/google/uuid"
)

type Message = *schema.AgenticMessage

func main() {
	sessionID := flag.String("session", "", "ID phiên cần mở")
	traceEnabled := flag.Bool("trace", false, "Ghi trace của model và tool")
	flag.Parse()

	// Đăng ký callback một lần khi khởi động. Trace được ghi ra stderr.
	if *traceEnabled {
		logger := log.New(os.Stderr, "[trace] ", 0)
		callbacks.AppendGlobalHandlers(newTraceHandler(logger))
	}

	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "Không nạp được file .env.")
		os.Exit(1)
	}

	apiKey := os.Getenv("GWEN_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Hãy đặt API_KEY trong .env hoặc trong PowerShell.")
		os.Exit(1)
	}

	// ctx := context.Background()
	// client, err := agenticopenai.NewResponsesModel(ctx, &agenticopenai.ResponsesConfig{
	// 	APIKey: apiKey,
	// 	Model:  os.Getenv("OPENAI_MODEL"),
	// })

	ctxConfig := context.Background()
	modelMaxRetries := 4
	client, err := agenticopenai.NewResponsesModel(ctxConfig, &agenticopenai.ResponsesConfig{
		APIKey:     apiKey,
		Model:      os.Getenv("GWEN_MODEL"),
		BaseURL:    os.Getenv("GWEN_BASE_URL"),
		MaxRetries: &modelMaxRetries,
	})

	if err != nil {
		fmt.Fprintln(os.Stderr, "Lỗi tạo client:", err)
		os.Exit(1)
	}

	countTool, err := newCountTool()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Lỗi tạo tool đếm:", err)
		os.Exit(1)
	}

	toolsConfig := adk.ToolsConfig{
		ToolsNodeConfig: compose.ToolsNodeConfig{
			Tools: []tool.BaseTool{newTimeTool(), countTool},
		},
	}

	backend, err := localbk.NewBackend(ctxConfig, &localbk.Config{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Lỗi tạo backend tệp:", err)
		os.Exit(1)
	}

	instruction := "Trả lời bằng tiếng Việt. Dùng đường dẫn tuyệt đối khi thao tác tệp."

	agent, err := deep.NewTyped(ctxConfig, &deep.TypedConfig[Message]{
		Name:        "OCC",
		ChatModel:   client,
		Instruction: instruction,
		ToolsConfig: toolsConfig,
		Backend:     backend,
		Handlers: []adk.TypedChatModelAgentMiddleware[Message]{
			&toolErrorMiddleware{},
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Lỗi tạo DeepAgent:", err)
		os.Exit(1)
	}

	runner := adk.NewTypedRunner(adk.TypedRunnerConfig[Message]{
		Agent:           agent,
		EnableStreaming: true,
	})
	scanner := bufio.NewScanner(os.Stdin)
	session, err := openChatSession(*sessionID)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Lỗi mở phiên:", err)
		os.Exit(1)
	}
	fmt.Println("Mã phiên:", session.ID)
	if *sessionID != "" {
		for _, message := range session.GetMessages() {
			if message == nil {
				continue
			}
			switch message.Role {
			case schema.AgenticRoleTypeUser:
				if text := msgops.UserText(message); text != "" {
					fmt.Println("Bạn:", text)
				}
			case schema.AgenticRoleTypeAssistant:
				if text := msgops.AssistantText(message); text != "" {
					fmt.Println("AI:", text)
				}
			}
		}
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

		if err := session.Append(schema.UserAgenticMessage(question)); err != nil {
			fmt.Fprintln(os.Stderr, "Lỗi lưu câu hỏi:", err)
			os.Exit(1)
		}
		messages := msgops.NormalizeMessagesForModelInput(session.GetMessages())
		turnCtx := ctxConfig
		if *traceEnabled {
			// Các lần gọi model và tool trong cùng câu hỏi dùng chung mã lượt.
			turnCtx = context.WithValue(ctxConfig, turnTraceKey{}, turnTrace{
				sessionID: session.ID,
				turnID:    uuid.NewString(),
			})
		}
		answerText, err := runTurn(turnCtx, runner, messages)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Lỗi xử lý lượt:", err)
			continue
		}
		if answerText == "" {
			continue
		}

		answer := &schema.AgenticMessage{
			Role: schema.AgenticRoleTypeAssistant,
			ContentBlocks: []*schema.ContentBlock{
				schema.NewContentBlock(&schema.AssistantGenText{Text: answerText}),
			},
		}
		if err := session.Append(answer); err != nil {
			fmt.Fprintln(os.Stderr, "Lỗi lưu câu trả lời:", err)
			os.Exit(1)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Lỗi đọc đầu vào:", err)
		os.Exit(1)
	}
}

func runTurn(
	ctx context.Context,
	runner *adk.TypedRunner[Message],
	messages []Message,
) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	events := runner.Run(ctx, messages)
	var answer string

	for event, ok := events.Next(); ok; event, ok = events.Next() {
		if event.Err != nil {
			return "", event.Err
		}
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}

		msg, err := displayMessage(event.Output.MessageOutput)
		if err != nil {
			return "", err
		}
		if msg == nil {
			continue
		}

		for _, block := range msg.ContentBlocks {
			if block == nil {
				continue
			}
			if call := block.FunctionToolCall; call != nil {
				fmt.Fprintln(os.Stderr, "Gọi tool:", call.Name)
			}
			if result := block.FunctionToolResult; result != nil {
				fmt.Fprintln(os.Stderr, "Nhận kết quả tool:", result.Name)
			}
		}

		if msg.Role != schema.AgenticRoleTypeAssistant {
			continue
		}

		var text strings.Builder
		for _, block := range msg.ContentBlocks {
			if block != nil && block.AssistantGenText != nil {
				text.WriteString(block.AssistantGenText.Text)
			}
		}
		if text.Len() > 0 {
			answer = text.String()
		}
	}

	return answer, nil
}

func displayMessage(output *adk.TypedMessageVariant[Message]) (Message, error) {
	printed := false
	printText := func(msg Message) {
		if msg == nil || msg.Role != schema.AgenticRoleTypeAssistant {
			return
		}
		for _, block := range msg.ContentBlocks {
			if block == nil || block.AssistantGenText == nil || block.AssistantGenText.Text == "" {
				continue
			}
			if !printed {
				fmt.Print("AI: ")
				printed = true
			}
			fmt.Print(block.AssistantGenText.Text)
		}
	}

	if !output.IsStreaming {
		printText(output.Message)
		if printed {
			fmt.Println()
		}
		return output.Message, nil
	}

	// Keep Eino's message assembly while displaying each chunk as it arrives.
	displayOutput := *output
	displayOutput.MessageStream = schema.StreamReaderWithConvert(output.MessageStream, func(chunk Message) (Message, error) {
		printText(chunk)
		return chunk, nil
	})
	msg, err := displayOutput.GetMessage()
	if printed {
		fmt.Println()
	}
	return msg, err
}

func openChatSession(sessionID string) (*Session[Message], error) {
	const dir = "data/sessions_agentic"

	if sessionID == "" {
		store, err := NewStore[Message](dir)
		if err != nil {
			return nil, err
		}
		return store.GetOrCreate(uuid.NewString())
	}

	id, err := uuid.Parse(sessionID)
	if err != nil {
		return nil, fmt.Errorf("ID phiên không hợp lệ: %w", err)
	}
	return loadSession[Message](filepath.Join(dir, id.String()+".jsonl"))
}
