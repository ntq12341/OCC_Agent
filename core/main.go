package main

import (
	"fmt"
	"os"
	"github.com/cloudwego/eino/schema"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Hãy nhập câu hỏi trong dấu ngoặc kép.")
		os.Exit(1)
	}

	question := os.Args[1]
	message := schema.UserAgenticMessage(question)

	fmt.Println("Vai trò:", message.Role)
	fmt.Println("Nội dung:", message.ContentBlocks[0].UserInputText.Text)
}