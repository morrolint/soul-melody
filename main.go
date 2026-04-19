package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Lint/soul-melody/internal/bootstrap"
)

func main() {
	apiKey := os.Getenv("MINIMAX_API_KEY")
	if apiKey == "" {
		fmt.Println("请设置 MINIMAX_API_KEY 环境变量")
		fmt.Println("export MINIMAX_API_KEY=your-api-key")
		os.Exit(1)
	}

	ctx := context.Background()
	sessionServiceURL := strings.TrimSpace(os.Getenv("SOUL_SESSION_SERVICE_URL"))
	if sessionServiceURL == "" {
		fmt.Println("请设置 SOUL_SESSION_SERVICE_URL 环境变量")
		fmt.Println("export SOUL_SESSION_SERVICE_URL=http://your-session-service")
		os.Exit(1)
	}
	sessionID := strings.TrimSpace(os.Getenv("SOUL_SESSION_ID"))
	if sessionID == "" {
		sessionID = "default"
	}

	fmt.Println("初始化 Soul Melody Agent Runtime...")
	app, err := bootstrap.Load(ctx, bootstrap.Config{
		APIKey:            apiKey,
		SessionServiceURL: sessionServiceURL,
		SessionID:         sessionID,
		SpecPath:          "config.json",
	})
	if err != nil {
		fmt.Printf("初始化 Agent Runtime 失败: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := app.Cleanup(ctx); err != nil {
			fmt.Printf("清理应用资源失败: %v\n", err)
		}
	}()

	if err := app.Runtime.Start(ctx, app.SessionID); err != nil {
		fmt.Printf("启动 Agent Runtime 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Soul Melody Agent Runtime 初始化完成！")
	fmt.Println()
	fmt.Println("=== Soul Melody ===")
	fmt.Println("我是你的创意伴侣，可以和你对话，也可以帮你生成音乐。")
	fmt.Printf("当前 session: %s\n", app.SessionID)
	fmt.Println("输入 'quit' 或 'exit' 退出")
	fmt.Println("===================")
	fmt.Println()
	defer func() {
		if err := app.Runtime.Stop(ctx); err != nil {
			fmt.Printf("停止 Agent Runtime 失败: %v\n", err)
		}
	}()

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

		stream, err := app.Runtime.Stream(ctx, app.SessionID, input)
		if err != nil {
			fmt.Printf("错误: %v\n", err)
			continue
		}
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
		stream.Close()
		fmt.Println()
		fmt.Println()
	}
}
