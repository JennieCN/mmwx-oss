package childmode

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"mmwx-oss/internal/config"
)

// Run starts the MMWX child mode HTTP server and, when configured for
// websocket mode with a master URL, the outbound WS client, blocking until
// shutdown signal or fatal listen error.
func Run(appCfg *config.Config) error {
	cfg := ResolveConfig(appCfg)
	srv := NewServer(cfg)

	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Printf(
		"[Child Mode] Configured: master=%s, mode=%s, listen=%s\n",
		cfg.MasterURL,
		cfg.ConnectionMode,
		cfg.ListenAddr,
	)

	wsCtx, cancelWS := context.WithCancel(context.Background())
	defer cancelWS()

	var wsWG sync.WaitGroup
	if cfg.MasterURL != "" && strings.EqualFold(cfg.ConnectionMode, "websocket") {
		wsClient := NewWSClient(cfg, srv)
		wsWG.Add(1)
		go func() {
			defer wsWG.Done()
			if err := wsClient.Run(wsCtx); err != nil && !errors.Is(err, context.Canceled) {
				srv.logger.Printf("ws client exited: %v", err)
			}
		}()
	}

	errCh := make(chan error, 1)
	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case sig := <-sigCh:
		fmt.Printf("[Child Mode] received signal %s, shutting down...\n", sig)
		cancelWS()
		wsWG.Wait()
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpSrv.Shutdown(shutCtx)
	case err := <-errCh:
		cancelWS()
		wsWG.Wait()
		return err
	}
}
