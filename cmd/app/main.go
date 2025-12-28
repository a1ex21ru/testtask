package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"testtask/internal/adapter/postgres"
	"testtask/internal/configs"
	"testtask/internal/handlers"
	"testtask/internal/models"
	"testtask/internal/service"
)

func main() {

	ctx := context.Background()

	config, err := configs.ReadConfig("./", "config", "env")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(config)

	store, err := postgres.NewClient(ctx, *config)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close(ctx)

	wService := service.NewService(store)
	handler := handlers.NewHandler(wService)

	server := new(models.Server)
	go func() {
		if err = server.Run(config.AppPort, handler.InitRoutes()); err != nil {
			log.Fatalf("Failed to start server, err: %v", err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	if err = server.Shutdown(ctx); err != nil {
		log.Println(ctx, "error server shutting", "err", err.Error())
	}

}
