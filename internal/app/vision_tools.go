package app

import (
	"evilmaid/internal/config"
	"evilmaid/internal/mcp"
	"evilmaid/internal/vision"

	"go.uber.org/zap"
)

func registerVisionTools(mcpServer *mcp.Server, cfg *config.Config, logger *zap.Logger) {
	vision.RegisterAnalyzeImageTool(mcpServer, cfg, logger)
}
