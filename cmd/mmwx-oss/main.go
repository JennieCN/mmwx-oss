package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"mmwx-oss/internal/agentws"
	"mmwx-oss/internal/auth"
	"mmwx-oss/internal/childmode"
	"mmwx-oss/internal/config"
	"mmwx-oss/internal/httpapi"
	"mmwx-oss/internal/ops"
	"mmwx-oss/internal/rpc"
	"mmwx-oss/internal/scheduler"
	"mmwx-oss/internal/securechan"
	"mmwx-oss/internal/storage"
)

func loadTLSConfig(certPath, keyPath string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, fmt.Errorf("load TLS key pair (cert=%q key=%q): %w", certPath, keyPath, err)
	}
	return &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{cert},
	}, nil
}

// newAgentWSServer 初始化 Agent WebSocket 服务，并从数据库加载或生成持久化 Ed25519 签名私钥注入 SigningPrivKey。
func newAgentWSServer(ctx context.Context, db *sql.DB) (*agentws.Server, error) {
	signingPrivKey, err := agentws.LoadOrCreateSigningKey(ctx, db)
	if err != nil {
		return nil, err
	}
	wsSrv := agentws.NewServer(db)
	wsSrv.SigningPrivKey = signingPrivKey
	return wsSrv, nil
}

func main() {
	dataDir := flag.String("data-dir", "", "data directory (overrides MMWX_DATA_DIR, default ./data)")
	listenAddr := flag.String("listen", "", "listen address (overrides MMWX_LISTEN_ADDR, default 127.0.0.1:12889)")
	tlsCert := flag.String("tls-cert", "", "TLS certificate PEM file path (overrides MMWX_TLS_CERT; requires --tls-key)")
	tlsKey := flag.String("tls-key", "", "TLS private key PEM file path (overrides MMWX_TLS_KEY; requires --tls-cert)")
	flag.Parse()

	cfg, err := config.LoadWithOptions(config.LoadOptions{
		DataDir:    *dataDir,
		ListenAddr: *listenAddr,
		TLSCert:    *tlsCert,
		TLSKey:     *tlsKey,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	if os.Getenv("MMWX_MODE") == "child" {
		if err := childmode.Run(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "child mode error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	var tlsCfg *tls.Config
	if cfg.TLSEnabled() {
		tlsCfg, err = loadTLSConfig(cfg.TLSCert, cfg.TLSKey)
		if err != nil {
			fmt.Fprintf(os.Stderr, "tls config error: %v\n", err)
			os.Exit(1)
		}
	}

	initCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	store, err := storage.Open(initCtx, cfg.Database)
	if err != nil {
		fmt.Fprintf(os.Stderr, "storage open error: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = store.Close() }()

	applied, err := store.Migrate(initCtx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "migrate error: %v\n", err)
		os.Exit(1)
	}

	authMgr := auth.NewManager(store.DB)
	loadedSessions, err := authMgr.LoadSessions(initCtx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load sessions error: %v\n", err)
		os.Exit(1)
	}

	scMgr, err := securechan.NewManager(nil, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "securechan init error: %v\n", err)
		os.Exit(1)
	}

	appCtx, appCancel := context.WithCancel(context.Background())
	defer appCancel()

	syncer := scheduler.NewForwardSyncer(store.DB)

	// Register domain ops into the global RPC registry bound to store.
	ops.RegisterAllWithStore(store, rpc.DefaultRegistry, ops.Options{
		SubscribesDir: filepath.Join(cfg.DataDir, "subscribes"),
		AuthMgr:       authMgr,
		ForwardSync: func(ctx context.Context, serverIDs []int64, chainIDs ...int64) (any, error) {
			return syncer.SyncServersForwarding(ctx, serverIDs, chainIDs...)
		},
	})

	sched := scheduler.NewScheduler(store.DB, scheduler.WithForwardSyncer(syncer))
	sched.Start(appCtx)
	defer sched.Stop()

	wsSrv, err := newAgentWSServer(initCtx, store.DB)
	if err != nil {
		fmt.Fprintf(os.Stderr, "agentws signing key init error: %v\n", err)
		os.Exit(1)
	}
	go wsSrv.StartCleanupLoop(appCtx)
	defer wsSrv.Close()

	apiSrv := httpapi.NewServer(store.DB, store.Driver, scMgr, authMgr, rpc.DefaultRegistry)
	rootMux := http.NewServeMux()
	rootMux.Handle(agentws.AgentWSPath, wsSrv)
	rootMux.Handle("/", apiSrv.Handler())

	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           rootMux,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig:         tlsCfg,
	}

	listenDisplay := cfg.ListenAddr
	if tlsCfg != nil {
		listenDisplay = "https://" + cfg.ListenAddr
	}
	fmt.Printf(
		"mmwx-oss listening on %s (data_dir=%s driver=%s newly_applied=%v sessions=%d)\n",
		listenDisplay,
		cfg.DataDir,
		store.Driver,
		applied,
		loadedSessions,
	)

	errCh := make(chan error, 1)
	go func() {
		var serveErr error
		if tlsCfg != nil {
			serveErr = httpSrv.ListenAndServeTLS("", "")
		} else {
			serveErr = httpSrv.ListenAndServe()
		}
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		fmt.Printf("received signal %s, shutting down...\n", sig)
		appCancel()
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutCancel()
		if err := httpSrv.Shutdown(shutCtx); err != nil {
			fmt.Fprintf(os.Stderr, "http shutdown error: %v\n", err)
		}
	case err := <-errCh:
		if err != nil {
			fmt.Fprintf(os.Stderr, "http server error: %v\n", err)
			os.Exit(1)
		}
	}
}
