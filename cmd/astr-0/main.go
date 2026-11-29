package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"astr-0/internal/game"
	"astr-0/internal/web"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()

	savePath, _ := game.DefaultSavePath()
	state, _ := game.LoadOrNewState(savePath, nil)

	srv := web.NewServer(state, savePath)
	httpSrv := &http.Server{
		Addr:    *addr,
		Handler: srv.Handler(),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Printf("ASTR-0 Web UI running at http://%s\n", *addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "server error: %v\n", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	srv.Stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)

	if savePath != "" {
		if err := state.Save(savePath); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to save state: %v\n", err)
		}
	}
}
