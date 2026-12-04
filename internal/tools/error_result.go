package tools

import (
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcp.AddTool は IsError が true のとき、第2戻り値からコンテンツを生成しない。
func structuredToolError(envelope any) (*mcp.CallToolResult, any, error) {
	body, err := json.Marshal(envelope)
	if err != nil {
		return nil, nil, fmt.Errorf("ツールのエラーエンベロープを JSON に変換できません: %w", err)
	}
	return &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(body)}},
		StructuredContent: envelope,
		IsError:           true,
	}, nil, nil
}
