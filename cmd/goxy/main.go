package main

import (
	"flag"
	"fmt"
	"os"

	"go.uber.org/zap"

	"goxy/internal/config"
	"goxy/internal/logger"
	"goxy/internal/mock"
	"goxy/internal/proxy"
	"goxy/internal/transport"
)

func main() {
	// Check for mock mode first (before flag parse; os.Args[1]=="mock")
	if len(os.Args) > 1 && os.Args[1] == "mock" {
		mock.Start(":8081")
		return
	}

	// --debug flag: enables DebugLevel logging + details on timeouts/keep-alives/
	// conn reuses/dials (via transport pkg). Overrides cfg.Server.Debug. E.g., ./goxy --debug
	debugFlag := flag.Bool("debug", false, "enable debug logging for timeouts, keep-alives, conn reuses/dials")
	flag.Parse()

	// Load full config (serverconfig.yaml + redirectconfig.yaml + blockconfig.yaml)
	// Server.Debug from yaml (CLI overrides)
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Config load failed: %v\n", err)
		os.Exit(1)
	}
	// CLI --debug takes precedence over yaml Server.Debug
	if *debugFlag {
		cfg.Server.Debug = true
	}

	// Logger with debug support from cfg (level + dev encoder; transport/server
	// logs applied conn settings if true)
	log, err := logger.New(cfg.Server.Debug)
	if err != nil {
		fmt.Printf("Logger init failed: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("starting goxy proxy", zap.String("addr", cfg.Server.Listen), zap.Bool("debug", cfg.Server.Debug))

	// Server from transport pkg (applies cfg timeouts/idle for keep-alives; debug
	// logs settings if cfg.Server.Debug)
	// Handler now takes cfg (incl. Server.Debug, policy configs)
	server := transport.NewServer(cfg.Server.Listen, proxy.Handler(log, cfg), cfg, log, cfg.Server.Debug)
	if err := server.ListenAndServe(); err != nil {
		log.Error("proxy server error", zap.Error(err))
	}
}
