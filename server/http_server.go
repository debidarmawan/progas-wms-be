package server

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"progas-wms-be/constant"
	"strconv"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func ServeHTTP(db *gorm.DB) {
	f := fiber.New(fiber.Config{
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	})
	f.Use(RequestId)

	Routes(f, db)

	var port int
	defaultPort := 3131
	if portEnv, ok := os.LookupEnv(constant.Port); ok {
		portInt, err := strconv.Atoi(portEnv)
		if err != nil {
			port = defaultPort
		} else {
			port = portInt
		}
	} else {
		port = defaultPort
	}

	listenerPort := fmt.Sprintf(":%d", port)
	log.Printf("listening on %s", listenerPort)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- f.Listen(listenerPort)
	}()

	select {
	case err := <-errCh:
		// Listen only returns on a bind/runtime failure; a port clash must fail fast.
		if err != nil {
			log.Fatalf("http server failed: %v", err)
		}
	case <-ctx.Done():
		log.Println("shutting down http server")
		if err := f.ShutdownWithTimeout(10 * time.Second); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}
}
