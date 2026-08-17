package main

import (
	"context"
	"errors"
	"github.com/wyw14/cry040/internal/config"
	"github.com/wyw14/cry040/internal/repository"
	qualityhttp "github.com/wyw14/cry040/internal/transport/http"
	"go.uber.org/zap"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.RuntimeFromEnvironment()
	log, _ := zap.NewProduction()
	defer log.Sync()
	srv := http.Server{Addr: cfg.Bind, Handler: qualityhttp.RuleAPI(repository.NewRulesMemory(), log), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("http", zap.Error(err))
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
}
