package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/myleadkart/student-api/internal/config"

	"github.com/myleadkart/student-api/internal/http/middleware"
	"github.com/myleadkart/student-api/internal/http/routes"
	postgres "github.com/myleadkart/student-api/internal/storage/postgres"
)

func main() {
	cfg := config.MustLoad()
	fmt.Printf("%+v\n", cfg)
	storage, err := postgres.New(cfg)

	if err != nil {
		log.Fatal(err)
	}

	slog.Info("storage Initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))
	
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	routes.RegisterRoutes(router, storage)

	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	slog.Info("Server Started ", slog.String("address", cfg.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("Failed to Started the Server")
		}
	}()

	<-done

	slog.Info("Shutting Down the Server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to Shutdown Server", slog.String("error", err.Error()))
	}

	slog.Info("Server Shutdown Successfully...")

}
