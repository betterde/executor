package svc

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/betterde/executor/config"
	"github.com/betterde/executor/internal/journal"
	"github.com/betterde/executor/svc/runner"
	"github.com/restatedev/sdk-go/server"
	"go.uber.org/zap/exp/zapslog"
)

func Run(ctx context.Context) {
	srv := server.NewRestate()

	srv.Bind(runner.InitService()).WithIdentityV1()

	handler := zapslog.NewHandler(journal.Logger.Core(), zapslog.WithName(journal.Logger.Name()))

	srv.WithLogger(handler, true)

	go func() {
		if err := srv.Start(ctx, config.Conf.HTTP.Listen); err != nil {
			journal.Logger.Sugar().Error(err)
			os.Exit(1)
		}
	}()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	<-signalChan
	fmt.Print("\r\033[K")
	journal.Logger.Sugar().Info("Shutdown signal received, exiting...")

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

}
