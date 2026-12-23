// api は、タスク管理の HTTP API を起動します。
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"example.com/production-ready/internal/api"
	"example.com/production-ready/internal/task"
)

// shutdownTimeout は、処理中のリクエストの完了を待つ上限です。
const shutdownTimeout = 8 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(context.Background(), logger); err != nil {
		logger.Error("exit", "error", err)
		os.Exit(1)
	}
}

// config は、環境変数から読む設定です。
type config struct {
	addr      string
	dbPath    string
	demoDelay time.Duration // 動きを見るための、わざとの待ち時間
}

func loadConfig() (config, error) {
	c := config{addr: "127.0.0.1:8080", dbPath: "tasks.db"}
	if v := os.Getenv("ADDR"); v != "" {
		c.addr = v
	}
	if v := os.Getenv("DB_PATH"); v != "" {
		c.dbPath = v
	}
	if v := os.Getenv("DEMO_DELAY"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return config{}, fmt.Errorf("parse DEMO_DELAY: %w", err)
		}
		c.demoDelay = d
	}
	return c, nil
}

func run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	// Ctrl+C（SIGINT）か SIGTERM が届くと、ctx がキャンセルされる
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := task.Open(ctx, cfg.dbPath)
	if err != nil {
		return err
	}
	defer store.Close()

	handler := api.NewHandler(store, logger)
	if cfg.demoDelay > 0 {
		handler = delay(cfg.demoDelay, handler)
	}

	ln, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	logger.Info("listening", "addr", ln.Addr().String(), "gomaxprocs", runtime.GOMAXPROCS(0))

	context.AfterFunc(ctx, stop) // 2回目のシグナルは、すぐに終了させる

	if err := serve(ctx, logger, newServer(handler, logger), ln); err != nil {
		return err
	}
	logger.Info("stopped")
	return nil
}

// newServer は、タイムアウトを設定した http.Server を作ります。
func newServer(handler http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
}

// serve は、ctx がキャンセルされるまでリクエストを処理し、
// 処理中のリクエストが終わるのを待ってから戻ります。
func serve(ctx context.Context, logger *slog.Logger, srv *http.Server, ln net.Listener) error {
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	select {
	case err := <-serveErr: // 起動に失敗したときなど
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	logger.Info("shutting down")

	// ctx はキャンセル済みなので、待ち時間の context は新しく作る
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		srv.Close() // 待ちきれなかった接続は閉じる
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

// delay は、処理の前に d だけ待ちます。
func delay(d time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(d)
		next.ServeHTTP(w, r)
	})
}
