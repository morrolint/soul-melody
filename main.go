package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Lint/soul-melody/internal/agent"
	"github.com/Lint/soul-melody/internal/llm"
	"github.com/Lint/soul-melody/internal/tools"
	"github.com/cloudwego/eino/schema"
)

func main() {
	apiKey := os.Getenv("MINIMAX_API_KEY")
	if apiKey == "" {
		fmt.Println("请设置 MINIMAX_API_KEY 环境变量")
		fmt.Println("export MINIMAX_API_KEY=your-api-key")
		os.Exit(1)
	}

	ctx := context.Background()

	// 初始化 MiniMax ChatModel
	fmt.Println("初始化 MiniMax ChatModel...")
	chatModel := model.NewMiniMaxChatModel(apiKey)
	fmt.Println("ChatModel 初始化成功")

	// 初始化音乐工具
	musicTool := tools.NewMusicTool(apiKey)

	// 初始化 ReAct Agent
	fmt.Println("初始化 Soul Melody Agent...")
	soulAgent, err := agent.LoadAgent(ctx, chatModel, musicTool, nil)
	if err != nil {
		fmt.Printf("初始化 Agent 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Soul Melody 初始化完成！")
	fmt.Println()
	fmt.Println("=== Soul Melody ===")
	fmt.Println("我是你的创意伴侣，可以和你对话，也可以帮你生成音乐。")
	fmt.Println("输入 'quit' 或 'exit' 退出")
	fmt.Println("===================")
	fmt.Println()

	// REPL
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if input == "quit" || input == "exit" {
			fmt.Println("再见！")
			break
		}

		// 构建消息
		messages := []*schema.Message{
			schema.UserMessage(input),
		}

		// 流式调用 Agent
		stream, err := soulAgent.Stream(ctx, messages)
		if err != nil {
			fmt.Printf("错误: %v\n", err)
			continue
		}
		defer stream.Close()

		// 输出响应流
		for {
			chunk, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				fmt.Printf("\n错误: %v\n", err)
				break
			}
			if chunk != nil {
				fmt.Print(chunk.Content)
			}
		}
		fmt.Println()
		fmt.Println()
	}
}
