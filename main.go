package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"order-service/grpc"
	"order-service/route"
)

func main() {
	// Канал для graceful shutdown
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	log.Println("🚀 Starting Order Service...")

	// 1. Проверяем подключения перед запуском (опционально, для диагностики)
	log.Println("🔍 Performing pre-start connectivity checks...")
	if err := testConnectionsBeforeStart(); err != nil {
		log.Printf("⚠️  Connectivity check warnings: %v", err)
		log.Println("⚠️  Service will start anyway, but some dependencies may be unavailable")
	}

	// 2. Инициализируем GRPC клиенты
	log.Println("🔌 Initializing GRPC clients...")
	if err := grpc.InitClients(); err != nil {
		log.Printf("❌ Failed to initialize GRPC clients: %v", err)
		log.Println("⚠️  GRPC endpoints will not work properly")
	} else {
		defer func() {
			if cm := grpc.GetClientManager(); cm != nil {
				cm.Close()
				log.Println("✅ GRPC connections closed")
			}
		}()
		log.Println("✅ GRPC clients initialized successfully")
	}

	// 3. Запускаем HTTP сервер
	httpErr := make(chan error, 1)
	go func() {
		r := route.Route()
		log.Println("✅ HTTP routes initialized")

		port := getEnv("HTTP_PORT", ":8075")
		log.Printf("🌐 HTTP Server starting on %s", port)

		server := &http.Server{
			Addr:         port,
			Handler:      r,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		log.Println("✅ Order Service is ready to handle requests")
		httpErr <- server.ListenAndServe()
	}()

	// 4. Ждем сигнал завершения или ошибку
	select {
	case sig := <-stopChan:
		log.Printf("📡 Received signal: %v. Shutting down gracefully...", sig)

		// Здесь можно добавить graceful shutdown для других компонентов
		time.Sleep(1 * time.Second) // Даем время для завершения активных запросов

	case err := <-httpErr:
		if err != nil && err != http.ErrServerClosed {
			log.Printf("❌ HTTP server error: %v", err)
		}
	}

	log.Println("👋 Server shutdown complete")
}

// testConnectionsBeforeStart проверяет доступность сервисов перед запуском
func testConnectionsBeforeStart() error {
	// Адреса для проверки (те же, что используются в GRPC клиентах)
	addresses := []struct {
		name string
		addr string
	}{
		{"Users GRPC", "user-service:50063"},
		{"Market GRPC", "market-service:50061"},
		{"Reservations GRPC", "reserv-service:50062"},
	}

	log.Println("Checking GRPC service availability...")

	for _, svc := range addresses {
		log.Printf("  Testing %s at %s...", svc.name, svc.addr)

		// TCP проверка доступности
		conn, err := net.DialTimeout("tcp", svc.addr, 3*time.Second)
		if err != nil {
			log.Printf("  ⚠️  %s is not reachable: %v", svc.name, err)
			continue // Продолжаем проверку других сервисов
		}
		conn.Close()
		log.Printf("  ✅ %s is reachable", svc.name)
	}

	log.Println("✅ Pre-start checks completed")
	return nil
}

// getEnv получает переменную окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
