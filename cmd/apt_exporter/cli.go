package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/mnorrsken/apt_exporter/internal/hook"
	"github.com/mnorrsken/apt_exporter/internal/service"
)

// Commands.
const (
	cmdServe            = "serve"
	cmdVersion          = "version"
	cmdHookInstall      = "hook install"
	cmdHookUninstall    = "hook uninstall"
	cmdServiceInstall   = "service install"
	cmdServiceUninstall = "service uninstall"
)

type options struct {
	command string

	listenAddress   string
	metricsPath     string
	refreshInterval time.Duration
	rootfs          string
	logLevel        string

	// hook and service subcommands.
	endpoint string
	hookPath string
	subRoot  string
	unitPath string
	execPath string
}

// helpRequested is returned when -h or --help was given. Text is the help to print.
type helpRequested struct{ text string }

func (h *helpRequested) Error() string { return "help requested" }

const usageHead = `Prometheus exporter for APT package upgrades.

Usage:
  apt_exporter [flags] [serve]
  apt_exporter hook install|uninstall [flags]
  apt_exporter service install|uninstall [flags]

Flags can also be set with environment variables named APT_EXPORTER_<FLAG>,
with "." and "-" replaced by "_" (for example APT_EXPORTER_LOG_LEVEL).
`

// parseArgs parses the command line (without the program name).
func parseArgs(args []string) (*options, error) {
	o := &options{}

	global := newFlagSet("apt_exporter")
	global.StringVar(&o.listenAddress, "web.listen-address", ":9120", "Address to listen on for web interface and telemetry.")
	global.StringVar(&o.metricsPath, "web.telemetry-path", "/metrics", "Path under which to expose metrics.")
	global.DurationVar(&o.refreshInterval, "apt.refresh-interval", 24*time.Hour, "Interval between periodic APT cache refreshes.")
	global.StringVar(&o.rootfs, "apt.rootfs", "/", "Root filesystem path (set to /host when running in a container).")
	global.StringVar(&o.logLevel, "log.level", "info", "Log level (debug, info, warn, error).")
	showVersion := global.Bool("version", false, "Show application version.")

	if err := parseWithEnv(global, args, usageHead); err != nil {
		return nil, err
	}
	if *showVersion {
		o.command = cmdVersion
		return o, nil
	}
	switch o.logLevel {
	case "debug", "info", "warn", "error":
	default:
		return nil, fmt.Errorf("enum value must be one of debug,info,warn,error, got '%s'", o.logLevel)
	}

	rest := global.Args()
	if len(rest) == 0 || rest[0] == "serve" {
		o.command = cmdServe
		if len(rest) > 0 {
			// Allow flags after "serve" too.
			if err := parseWithEnv(global, rest[1:], usageHead); err != nil {
				return nil, err
			}
			if global.NArg() > 0 {
				return nil, fmt.Errorf("unexpected %s", global.Arg(0))
			}
		}
		return o, nil
	}

	group := rest[0]
	if (group != "hook" && group != "service") || len(rest) < 2 {
		return nil, fmt.Errorf("expected command but got %q", rest[0])
	}
	o.command = group + " " + rest[1]

	sub := newFlagSet("apt_exporter " + o.command)
	switch o.command {
	case cmdHookInstall:
		sub.StringVar(&o.endpoint, "endpoint", hook.DefaultEndpoint, "Reload endpoint URL.")
		sub.StringVar(&o.hookPath, "hook-path", hook.DefaultHookPath, "APT hook file path.")
		sub.StringVar(&o.subRoot, "rootfs", "/", "Root filesystem prefix.")
	case cmdHookUninstall:
		sub.StringVar(&o.hookPath, "hook-path", hook.DefaultHookPath, "APT hook file path.")
		sub.StringVar(&o.subRoot, "rootfs", "/", "Root filesystem prefix.")
	case cmdServiceInstall:
		sub.StringVar(&o.unitPath, "unit-path", service.DefaultUnitPath, "Systemd unit file path.")
		sub.StringVar(&o.execPath, "exec-path", service.DefaultExecPath, "Path to apt_exporter binary.")
	case cmdServiceUninstall:
		sub.StringVar(&o.unitPath, "unit-path", service.DefaultUnitPath, "Systemd unit file path.")
	default:
		return nil, fmt.Errorf("expected command but got %q", o.command)
	}
	if err := parseWithEnv(sub, rest[2:], "Usage:\n  apt_exporter "+o.command+" [flags]\n"); err != nil {
		return nil, err
	}
	if sub.NArg() > 0 {
		return nil, fmt.Errorf("unexpected %s", sub.Arg(0))
	}
	return o, nil
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return fs
}

// parseWithEnv applies APT_EXPORTER_* environment variables, then the arguments.
func parseWithEnv(fs *flag.FlagSet, args []string, head string) error {
	var envErr error
	fs.VisitAll(func(f *flag.Flag) {
		if f.Name == "version" || envErr != nil {
			return
		}
		name := "APT_EXPORTER_" + strings.ToUpper(strings.NewReplacer(".", "_", "-", "_").Replace(f.Name))
		if v, ok := os.LookupEnv(name); ok {
			if err := fs.Set(f.Name, v); err != nil {
				envErr = fmt.Errorf("invalid value %q for %s: %w", v, name, err)
			}
		}
	})
	if envErr != nil {
		return envErr
	}
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		var b strings.Builder
		b.WriteString(head)
		b.WriteString("\nFlags:\n")
		fs.SetOutput(&b)
		fs.PrintDefaults()
		fs.SetOutput(io.Discard)
		return &helpRequested{text: b.String()}
	}
	return err
}
