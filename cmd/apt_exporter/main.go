package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/mnorrsken/apt_exporter/internal/apt"
	"github.com/mnorrsken/apt_exporter/internal/collector"
	"github.com/mnorrsken/apt_exporter/internal/hook"
	"github.com/mnorrsken/apt_exporter/internal/service"
	"github.com/mnorrsken/apt_exporter/internal/watcher"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	version   = "dev"
	buildDate = "unknown"
)

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		var help *helpRequested
		if errors.As(err, &help) {
			fmt.Print(help.text)
			return
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	listenAddress := &opts.listenAddress
	metricsPath := &opts.metricsPath
	refreshInterval := &opts.refreshInterval
	rootfs := &opts.rootfs
	logLevel := &opts.logLevel

	switch opts.command {
	case cmdVersion:
		fmt.Printf("%s (built %s)\n", version, buildDate)
		return

	case cmdHookInstall:
		if err := hook.Install(opts.hookPath, opts.endpoint, opts.subRoot); err != nil {
			fmt.Fprintf(os.Stderr, "error installing hook: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("APT hook installed successfully.")
		return

	case cmdHookUninstall:
		if err := hook.Uninstall(opts.hookPath, opts.subRoot); err != nil {
			fmt.Fprintf(os.Stderr, "error uninstalling hook: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("APT hook uninstalled successfully.")
		return

	case cmdServiceInstall:
		if err := service.Install(opts.unitPath, opts.execPath); err != nil {
			fmt.Fprintf(os.Stderr, "error installing service: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Systemd unit installed at %s.\n", opts.unitPath)
		fmt.Println("Run: sudo systemctl daemon-reload && sudo systemctl enable --now apt-exporter")
		return

	case cmdServiceUninstall:
		if err := service.Uninstall(opts.unitPath); err != nil {
			fmt.Fprintf(os.Stderr, "error uninstalling service: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Systemd unit removed.")
		fmt.Println("Run: sudo systemctl disable --now apt-exporter && sudo systemctl daemon-reload")
		return
	}

	// Set up logger.
	var level slog.Level
	switch *logLevel {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	logger.Info("starting apt_exporter", "version", version, "listen", *listenAddress, "rootfs", *rootfs)

	// Set up cache and collector.
	cache := collector.NewCache()
	col := collector.NewAptCollector(cache)
	prometheus.MustRegister(col)

	// Set up trigger channel (buffered to coalesce).
	triggerCh := make(chan struct{}, 1)

	// Set up context with signal handling.
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	// Check if apt-get is available.
	runner := apt.NewRunner(*rootfs)
	if runner.Available() {
		// Start update loop and watcher.
		go updateLoop(ctx, triggerCh, runner, cache, logger)

		// Trigger initial update.
		triggerCh <- struct{}{}

		// Start watcher.
		watchPaths := []string{
			filepath.Join(*rootfs, "var", "lib", "apt", "lists"),
			filepath.Join(*rootfs, "var", "lib", "dpkg"),
		}
		w := watcher.New(triggerCh, watchPaths, *refreshInterval, logger)
		go func() {
			if err := w.Run(ctx); err != nil {
				logger.Error("watcher error", "err", err)
			}
		}()
	} else {
		logger.Warn("apt-get not found, sleeping until a supported package manager is available")
	}

	// Set up HTTP server.
	mux := http.NewServeMux()
	mux.Handle(*metricsPath, promhttp.Handler())
	mux.HandleFunc("/-/reload", func(w http.ResponseWriter, r *http.Request) {
		select {
		case triggerCh <- struct{}{}:
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, "Reload triggered.")
		default:
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, "Reload already pending.")
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `<html>
<head><title>APT Exporter</title></head>
<body>
<h1>APT Exporter</h1>
<p><a href="%s">Metrics</a></p>
<p>Version: %s</p>
</body>
</html>`, *metricsPath, version)
	})

	server := &http.Server{
		Addr:              *listenAddress,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		logger.Info("shutting down HTTP server")
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	logger.Info("listening", "address", *listenAddress)
	err = server.ListenAndServe()
	cancel()
	if err != http.ErrServerClosed {
		logger.Error("HTTP server error", "err", err)
		os.Exit(1)
	}
}

func updateLoop(ctx context.Context, triggerCh <-chan struct{}, runner *apt.Runner, cache *collector.Cache, logger *slog.Logger) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-triggerCh:
			output, err := runner.Run(ctx)
			if err != nil {
				logger.Error("apt-get failed", "err", err)
				continue
			}
			result, err := apt.Parse(output)
			if err != nil {
				logger.Error("parse failed", "err", err)
				continue
			}
			reboot := apt.CheckReboot(runner.RootFS())
			cache.Update(result, reboot)
			logger.Info("cache updated", "pending", result.TotalPending(), "reboot_required", reboot)
		}
	}
}
