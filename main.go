package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer(
		"Obsidian Go Server",
		"1.0.0",
	)

	s.AddTool(mcp.NewTool("read_memo",
		mcp.WithDescription("指定されたパスのメモの内容を読み込みます"),
		mcp.WithString("relative_path", mcp.Required()),
	), readMemoHandler)

	if err := server.ServeStdio(s); err != nil {
		fmt.Println("Error starting server:", err)
		os.Exit(1)
	}
}

func readMemoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	relPath, err := request.RequireString("relative_path")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("relative_pathが必要です: %v", err)), nil
	}

	vaultPath := os.Getenv("OBSIDIAN_VAULT_PATH")
	if vaultPath == "" {
		return mcp.NewToolResultError("環境変数 OBSIDIAN_VAULT_PATH が設定されていません"), nil
	}

	fullPath := filepath.Join(vaultPath, relPath)

	content, err := os.ReadFile(fullPath)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("ファイルの読み取りに失敗: %v", err)), nil
	}
	return mcp.NewToolResultText(string(content)), nil
}
