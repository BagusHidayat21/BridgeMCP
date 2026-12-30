package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"bridgemcp/internal/app"
	"bridgemcp/internal/tray"
	"bridgemcp/internal/version"
)

func main() {
	var (
		port        = flag.Int("port", -1, "override MCP_PORT (0 picks an ephemeral port)")
		host        = flag.String("host", "", "override MCP_HOST (default 127.0.0.1)")
		envPath     = flag.String("env", "", "path to .env file")
		headless    = flag.Bool("headless", false, "run without system tray and OS dialogs")
		noOpen      = flag.Bool("no-open", false, "do not auto-open the web console in browser")
		webDir      = flag.String("web-dir", "", "serve web UI from directory instead of embedded assets")
		showVersion = flag.Bool("version", false, "print version information and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s v%s (%s/%s, tray=%v, commit=%s)\n",
			version.Brand, version.Version, runtime.GOOS, runtime.GOARCH, tray.Supported, version.Commit)
		return
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, app.Options{
		EnvPath:  *envPath,
		Host:     *host,
		Port:     *port,
		Headless: *headless,
		NoOpen:   *noOpen,
		WebDir:   *webDir,
	}); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}
