package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/myleadkart/student-api/internal/config"
	students "github.com/myleadkart/student-api/internal/http/handlers/student"
	"github.com/myleadkart/student-api/internal/storage/sqlite"
)

func main() {
	// load config
	cfg := config.MustLoad()
	// databse setup
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("storage Initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	//  ye line se ek box crete hote hai jiska naam router hai usme saare route path
	//   ke sath or methods ke sath likhe hote hai , router browser request ko dekhta
	//    hai ki vaha se konsi request aaye uske hisb se vo function execute kr deta hi asha
	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", students.New(storage))
	router.HandleFunc("GET /api/students/{id}", students.GetById(storage))

	// setup router
	// setup server

	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	slog.Info("Server Started ", slog.String("address", cfg.Addr))
	//fmt.Printf("Server Started Successfully... %s", cfg.HttpServer.Addr)

	// Gracefully Shutting Down the Server...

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
