package cmd

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/alexhokl/cbt/proto"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestValidateFlags(t *testing.T) {
	valid := serveOptions{Port: DefaultPort, DatabaseFilePath: "cbt.db"}

	tests := []struct {
		name    string
		modify  func(*serveOptions)
		wantErr string
	}{
		{"valid", func(*serveOptions) {}, ""},
		{"valid with tailscale", func(o *serveOptions) { o.Hostname, o.TailscaleAuthKey = "cbt", "tskey" }, ""},
		{"zero port", func(o *serveOptions) { o.Port = 0 }, "invalid port"},
		{"port too large", func(o *serveOptions) { o.Port = 65536 }, "invalid port"},
		{"no database", func(o *serveOptions) { o.DatabaseFilePath = "" }, "database file path"},
		{"hostname without a key", func(o *serveOptions) { o.Hostname = "cbt" }, "--ts-auth-key"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opts := valid
			test.modify(&opts)
			err := validateFlags(opts)
			if test.wantErr == "" {
				if err != nil {
					t.Errorf("expected no error but got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("expected an error containing %q but got %v", test.wantErr, err)
			}
		})
	}
}

func TestDefaultDatabaseFilePathIsInTheHomeDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if got, want := defaultDatabaseFilePath(), filepath.Join(home, ".cbt.db"); got != want {
		t.Errorf("expected %q but got %q", want, got)
	}
}

func TestBindEnvironmentVariablesToServeOptions(t *testing.T) {
	newServeCommand := func() (*cobra.Command, *serveOptions) {
		opts := &serveOptions{Port: DefaultPort, DatabaseFilePath: "default.db", TailscaleStateDirectory: "./tailscale-state"}
		cmd := &cobra.Command{Use: "serve"}
		flags := cmd.Flags()
		flags.IntVar(&opts.Port, "port", DefaultPort, "")
		flags.StringVar(&opts.DatabaseFilePath, "database", "default.db", "")
		flags.StringVar(&opts.TailscaleStateDirectory, "ts-state-dir", "./tailscale-state", "")
		return cmd, opts
	}

	t.Run("environment fills untyped flags", func(t *testing.T) {
		t.Setenv("CBT_PORT", "9090")
		t.Setenv("CBT_DATABASE", "/data/cbt.db")
		t.Setenv("CBT_HOSTNAME", "cbt")
		t.Setenv("CBT_TS_AUTH_KEY", "tskey")
		t.Setenv("CBT_TS_STATE_DIR", "/data/ts")
		initConfigInTempDir(t)

		cmd, opts := newServeCommand()
		bindEnvironmentVariablesToServeOptions(cmd, opts)

		want := serveOptions{Port: 9090, DatabaseFilePath: "/data/cbt.db", Hostname: "cbt", TailscaleAuthKey: "tskey", TailscaleStateDirectory: "/data/ts"}
		if *opts != want {
			t.Errorf("expected %+v but got %+v", want, *opts)
		}
	})

	t.Run("typed flags win", func(t *testing.T) {
		t.Setenv("CBT_PORT", "9090")
		t.Setenv("CBT_DATABASE", "/data/cbt.db")
		t.Setenv("CBT_TS_STATE_DIR", "/data/ts")
		initConfigInTempDir(t)

		cmd, opts := newServeCommand()
		if err := cmd.Flags().Parse([]string{"--port", "7070", "--database", "typed.db", "--ts-state-dir", "typed-ts"}); err != nil {
			t.Fatal(err)
		}
		bindEnvironmentVariablesToServeOptions(cmd, opts)

		if opts.Port != 7070 || opts.DatabaseFilePath != "typed.db" || opts.TailscaleStateDirectory != "typed-ts" {
			t.Errorf("expected the typed flags to be kept but got %+v", *opts)
		}
	})
}

// initConfigInTempDir points viper at a configuration file that does not
// exist, so the user's own configuration cannot leak into a test, and makes
// it read the environment.
func initConfigInTempDir(t *testing.T) {
	t.Helper()
	saved := rootOpts
	t.Cleanup(func() { rootOpts = saved })
	rootOpts = rootOptions{cfgFile: filepath.Join(t.TempDir(), "config.yaml")}
	initConfig()
}

func TestServeRejectsInvalidFlags(t *testing.T) {
	t.Setenv("OTEL_SDK_DISABLED", "true")
	if _, err := runCLI(t, "serve", "--port", "0", "--database", filepath.Join(t.TempDir(), "cbt.db")); err == nil {
		t.Error("expected serve to refuse port 0")
	}
}

func TestServeFailsWhenThePortIsTaken(t *testing.T) {
	t.Setenv("OTEL_SDK_DISABLED", "true")
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	port := listener.Addr().(*net.TCPAddr).Port

	if _, err := runCLI(t, "serve", "--port", fmt.Sprint(port), "--database", filepath.Join(t.TempDir(), "cbt.db")); err == nil {
		t.Error("expected serve to fail on a port already in use")
	}
}

func TestServeAnswersRequestsAndStopsOnSIGTERM(t *testing.T) {
	t.Setenv("OTEL_SDK_DISABLED", "true")

	// Take a free port, then give it to serve.
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	databasePath := filepath.Join(t.TempDir(), "cbt.db")

	// While this channel is registered a SIGTERM cannot terminate the test
	// process, even if it arrives before serve has registered its own.
	guard := make(chan os.Signal, 16)
	signal.Notify(guard, syscall.SIGTERM)
	defer signal.Stop(guard)

	done := make(chan error, 1)
	go func() {
		_, err := runCLI(t, "serve", "--port", fmt.Sprint(port), "--database", databasePath)
		done <- err
	}()

	address := fmt.Sprintf("127.0.0.1:%d", port)
	deadline := time.Now().Add(10 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", address, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("serve did not start listening on %s", address)
		}
		time.Sleep(20 * time.Millisecond)
	}

	// The local user is created before the first request, so a list works
	// against a fresh database straight away. The request goes through a
	// client of its own: running the CLI again here would share rootCmd and
	// the serve options with the serve command still running.
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	biases, err := proto.NewRecordServiceClient(conn).ListBiases(context.Background(), &proto.ListBiasesRequest{})
	_ = conn.Close()
	if err != nil {
		t.Fatalf("expected serve to answer a request: %v", err)
	}
	if len(biases.GetBiases()) == 0 {
		t.Error("expected the builtin biases to be seeded for the local user")
	}

	// Resend until serve returns, in case the first signal arrived before
	// serve was listening for it.
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.After(10 * time.Second)
	for {
		_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("expected a graceful shutdown but got %v", err)
			}
			if _, statErr := os.Stat(databasePath); statErr != nil {
				t.Errorf("expected the database file to be created: %v", statErr)
			}
			return
		case <-ticker.C:
		case <-timeout:
			t.Fatal("serve did not stop on SIGTERM")
		}
	}
}
