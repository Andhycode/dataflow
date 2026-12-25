package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"dataflow/internal/auth"
	"dataflow/internal/config"
	"dataflow/internal/database"
	"dataflow/internal/httpapi"
	"dataflow/internal/records"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("dataflow api: %v", err)
	}
}

func run() error {
	// .env bersifat opsional; environment variable dari shell tetap diutamakan.
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("konfigurasi: %w", err)
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(rootCtx, cfg.DatabaseURL, cfg.DBMaxConns, cfg.DBMinConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	authOptions := make([]auth.ServiceOption, 0, 1)
	if cfg.BootstrapAdminEmail != "" {
		authOptions = append(authOptions, auth.WithBootstrapAdminEmail(cfg.BootstrapAdminEmail))
	}
	authService, err := auth.NewService(pool, cfg.JWTSecret, cfg.JWTTTL, authOptions...)
	if err != nil {
		return fmt.Errorf("konfigurasi auth: %w", err)
	}
	bootstrapCtx, cancelBootstrap := context.WithTimeout(rootCtx, 5*time.Second)
	promoted, err := authService.EnsureBootstrapAdmin(bootstrapCtx)
	cancelBootstrap()
	if err != nil {
		return fmt.Errorf("bootstrap admin: %w", err)
	}
	if promoted {
		log.Println("bootstrap admin diterapkan dari BOOTSTRAP_ADMIN_EMAIL")
	}
	recordsService := records.NewService(pool)

	// Prewarm cache dashboard di background agar request pertama pengguna tidak
	// menanggung agregasi penuh (~9 detik). Tidak memblokir startup. WaitGroup
	// dipakai agar shutdown menunggu goroutine ini selesai sebelum pool.Close().
	prewarmWG := sync.WaitGroup{}
	prewarmCtx, prewarmCancel := context.WithTimeout(rootCtx, 20*time.Second)
	prewarmWG.Add(1)
	go func() {
		defer prewarmWG.Done()
		defer prewarmCancel()
		if _, err := recordsService.Dashboard(prewarmCtx); err != nil {
			log.Printf("prewarm dashboard gagal: %v", err)
		}
	}()
	stopPrewarm := func() {
		prewarmCancel()
		prewarmWG.Wait()
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewRouterWithEnv(cfg.Env, httpapi.DefaultFrontendDistDir, pool, authService, recordsService),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("DataFlow API mendengarkan di %s", cfg.HTTPAddr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			stopPrewarm()
			return fmt.Errorf("http server: %w", err)
		}
		stopPrewarm()
		return nil
	case <-rootCtx.Done():
		log.Println("sinyal shutdown diterima, menghentikan server...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		stopPrewarm()
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	stopPrewarm()
	log.Println("server berhenti dengan bersih")
	return nil
}
