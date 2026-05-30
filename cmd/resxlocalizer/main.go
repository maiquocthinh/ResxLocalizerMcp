package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/mark3labs/mcp-go/server"

	"resxlocalizer/internal/service"
	"resxlocalizer/internal/tools"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	srv := server.NewMCPServer(
		"resxlocalizer",
		"0.1.0-beta",
		server.WithResourceCapabilities(true, true),
		server.WithLogging(),
	)

	svc := service.NewService()
	tools.RegisterAll(srv, svc)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("resxlocalizer MCP server starting")

	go func() {
		<-ctx.Done()
		logger.Info("resxlocalizer shutting down")
		os.Exit(0)
	}()

	if err := server.ServeStdio(srv); err != nil {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
}
