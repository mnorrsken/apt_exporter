package main

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

// clearEnv removes APT_EXPORTER_* variables for the duration of the test.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "APT_EXPORTER_") {
			t.Setenv(name, "")
			os.Unsetenv(name)
		}
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		env   map[string]string
		check func(t *testing.T, o *options)
	}{
		{
			name: "defaults",
			check: func(t *testing.T, o *options) {
				if o.command != cmdServe || o.listenAddress != ":9120" || o.metricsPath != "/metrics" ||
					o.refreshInterval != 24*time.Hour || o.rootfs != "/" || o.logLevel != "info" {
					t.Errorf("unexpected defaults: %+v", o)
				}
			},
		},
		{
			name: "flags before and after serve",
			args: []string{"--log.level=debug", "serve", "--apt.refresh-interval", "1h"},
			check: func(t *testing.T, o *options) {
				if o.command != cmdServe || o.logLevel != "debug" || o.refreshInterval != time.Hour {
					t.Errorf("got %+v", o)
				}
			},
		},
		{
			name: "env sets flag",
			env:  map[string]string{"APT_EXPORTER_APT_REFRESH_INTERVAL": "30m", "APT_EXPORTER_WEB_LISTEN_ADDRESS": ":1"},
			check: func(t *testing.T, o *options) {
				if o.refreshInterval != 30*time.Minute || o.listenAddress != ":1" {
					t.Errorf("got %+v", o)
				}
			},
		},
		{
			name: "argument overrides env",
			args: []string{"--log.level=warn"},
			env:  map[string]string{"APT_EXPORTER_LOG_LEVEL": "debug"},
			check: func(t *testing.T, o *options) {
				if o.logLevel != "warn" {
					t.Errorf("logLevel = %q, want warn", o.logLevel)
				}
			},
		},
		{
			name: "version",
			args: []string{"--version"},
			check: func(t *testing.T, o *options) {
				if o.command != cmdVersion {
					t.Errorf("command = %q, want %q", o.command, cmdVersion)
				}
			},
		},
		{
			name: "hook install",
			args: []string{"hook", "install", "--endpoint", "http://x/-/reload", "--rootfs", "/host"},
			check: func(t *testing.T, o *options) {
				if o.command != cmdHookInstall || o.endpoint != "http://x/-/reload" || o.subRoot != "/host" ||
					o.hookPath == "" {
					t.Errorf("got %+v", o)
				}
			},
		},
		{
			name: "service install with env",
			args: []string{"service", "install"},
			env:  map[string]string{"APT_EXPORTER_EXEC_PATH": "/opt/apt_exporter"},
			check: func(t *testing.T, o *options) {
				if o.command != cmdServiceInstall || o.execPath != "/opt/apt_exporter" || o.unitPath == "" {
					t.Errorf("got %+v", o)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			o, err := parseArgs(tt.args)
			if err != nil {
				t.Fatalf("parseArgs(%q) error: %v", tt.args, err)
			}
			tt.check(t, o)
		})
	}
}

func TestParseArgsErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		env     map[string]string
		wantErr string
	}{
		{name: "bad log level", args: []string{"--log.level=trace"}, wantErr: "got 'trace'"},
		{name: "bad duration flag", args: []string{"--apt.refresh-interval=1x"}, wantErr: "apt.refresh-interval"},
		{name: "unknown flag", args: []string{"--nope"}, wantErr: "nope"},
		{name: "unknown command", args: []string{"frobnicate"}, wantErr: `"frobnicate"`},
		{name: "unknown subcommand", args: []string{"hook", "list"}, wantErr: `"hook list"`},
		{name: "extra argument after serve", args: []string{"serve", "extra"}, wantErr: "unexpected extra"},
		{name: "extra argument after hook", args: []string{"hook", "uninstall", "extra"}, wantErr: "unexpected extra"},
		{name: "global flag after hook", args: []string{"hook", "install", "--log.level=debug"}, wantErr: "log.level"},
		{
			name:    "bad duration env",
			env:     map[string]string{"APT_EXPORTER_APT_REFRESH_INTERVAL": "1x"},
			wantErr: `invalid value "1x" for APT_EXPORTER_APT_REFRESH_INTERVAL`,
		},
		{
			name:    "bad env in subcommand",
			args:    []string{"hook", "install"},
			env:     map[string]string{"APT_EXPORTER_ENDPOINT": "ok", "APT_EXPORTER_LOG_LEVEL": "trace"},
			wantErr: "got 'trace'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			_, err := parseArgs(tt.args)
			if err == nil {
				t.Fatalf("parseArgs(%q) succeeded, want error containing %q", tt.args, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestParseArgsHelp(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{args: []string{"--help"}, want: "-web.listen-address"},
		{args: []string{"-h"}, want: "APT_EXPORTER_<FLAG>"},
		{args: []string{"hook", "install", "--help"}, want: "-endpoint"},
		{args: []string{"service", "uninstall", "-h"}, want: "-unit-path"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			clearEnv(t)
			_, err := parseArgs(tt.args)
			var help *helpRequested
			if !errors.As(err, &help) {
				t.Fatalf("parseArgs(%q) error = %v, want helpRequested", tt.args, err)
			}
			if !strings.Contains(help.text, tt.want) {
				t.Errorf("help text missing %q:\n%s", tt.want, help.text)
			}
		})
	}
}
