package floo

import (
	"encoding/json"

	"github.com/openilink/openilink-hub/internal/builtin"
)

func init() {
	builtin.Register(builtin.AppManifest{
		Slug:        "floo",
		Name:        "Floo",
		Description: "通过 Floo MCP Server 让 AI 客户端构建并运行生产环境 Web 应用",
		Icon:        "🚀",
		Readme:      "Floo lets you create secure internal applications with your AI agent. 安装此 App 后，AI 客户端（如 Claude、Cursor 等）可以通过 Floo 的远程 MCP Server 连接其 40 个工具，管理托管、Postgres、认证、定时任务和存储。",
		Guide: "## Floo\n\nFloo is a platform for building and running production web apps with your agent: hosting, Postgres, auth, scheduled jobs and storage, managed through MCP.\n\n### 连接方式\n\nFloo 提供远程 MCP Server，支持 Streamable HTTP 传输。在 AI 客户端的 MCP 配置中添加：\n\n```json\n{\n  \"mcpServers\": {\n    \"floo\": {\n      \"url\": \"https://api.getfloo.com/mcp\",\n      \"headers\": {\n        \"Authorization\": \"Bearer {your_floo_key}\"\n      }\n    }\n  }\n}\n```\n\n将 `{your_floo_key}` 替换为你的 Floo API Key（环境变量 `FLOO_KEY`），也可以使用 OAuth 登录。API Key 可在下方「配置」中保存备查，连接时仍需填入客户端的 MCP 配置。\n\n### 可用能力\n\n连接后，AI 客户端可以调用 Floo 的 40 个 MCP 工具，例如：\n\n| 能力 | 说明 |\n|------|------|\n| Hosting | 创建、部署并运行 Web 应用 |\n| Postgres | 管理托管 Postgres 数据库 |\n| Auth | 为用户和 Agent 配置登录 |\n| Scheduled jobs | 创建和管理定时任务 |\n| Storage | 上传和管理文件存储 |\n\n### 更多信息\n\n- [Floo MCP 文档](https://getfloo.com/docs/guides/mcp)\n- [Floo 官网](https://getfloo.com)",
		Scopes: []string{},
		Events: []string{},
		ConfigSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"api_key": {
					"type": "string",
					"title": "Floo API Key",
					"description": "Your Floo API key (FLOO_KEY), used as the Bearer token for https://api.getfloo.com/mcp"
				}
			}
		}`),
	}, nil) // nil handler — the remote Floo MCP endpoint handles everything
}
