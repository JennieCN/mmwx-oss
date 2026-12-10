package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	configPath := flag.String("config", "/etc/mmwx-oss/agent.json", "探针 JSON 配置文件路径")
	flag.Parse()

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("[mmwx-oss-agent] 启动探针客户端（version=%s master=%s heartbeat=%v tls_insecure=%v）",
		agentVersion, cfg.MasterURL, cfg.HeartbeatInterval(), cfg.TLSInsecureEnabled())

	ag := NewAgent(cfg)
	if err := ag.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintf(os.Stderr, "探针异常退出: %v\n", err)
		os.Exit(1)
	}
}
