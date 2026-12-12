package cmd

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexhokl/cbt/database"
	"github.com/alexhokl/cbt/internal"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gorm.io/gorm"
)

// testService is a cbt server running in the test process, on a loopback
// port, backed by a database file in a temporary directory.
type testService struct {
	db      *gorm.DB
	address string
}

// startTestService starts the gRPC server the serve command builds, without
// Tailscale, so the commands can be run end to end. The local user exists
// before the first request, as it does when serve starts.
func startTestService(t *testing.T) *testService {
	t.Helper()

	db, err := database.Open(filepath.Join(t.TempDir(), "cbt.db"))
	if err != nil {
		t.Fatalf("failed to open the test database: %v", err)
	}
	if _, err := database.EnsureUser(db, database.LocalUsername); err != nil {
		t.Fatalf("failed to create the local user: %v", err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen on a loopback port: %v", err)
	}

	// The server logs every rejected request, which would bury the test
	// output; the tests assert on what the client reports instead.
	savedLogger := slog.Default()
	slog.SetDefault(slog.New(slog.DiscardHandler))
	t.Cleanup(func() { slog.SetDefault(savedLogger) })

	server := getGrpcServer(db, internal.DummyAuthenticationInterceptor, internal.DummyStreamAuthenticationInterceptor)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	return &testService{db: db, address: listener.Addr().String()}
}

// run executes the CLI with the given arguments against the service and
// returns what it wrote.
func (s *testService) run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	return runCLI(t, append([]string{"--service", s.address}, args...)...)
}

// mustRun is run that fails the test when the command fails.
func (s *testService) mustRun(t *testing.T, args ...string) string {
	t.Helper()
	out, err := s.run(t, args...)
	if err != nil {
		t.Fatalf("cbt %s failed: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

// runCLI executes the root command with the given arguments, isolated from
// the user's configuration and environment, and returns what it wrote to
// standard output and standard error.
func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()

	for _, name := range []string{"CBT_SERVICE", "CBT_INSECURE", "CBT_VERBOSE", "CBT_CONFIG"} {
		t.Setenv(name, "")
	}

	savedRootOpts := rootOpts
	t.Cleanup(func() { rootOpts = savedRootOpts })
	rootOpts = rootOptions{}
	resetFlags(rootCmd)
	t.Cleanup(func() { resetFlags(rootCmd) })

	configFile := filepath.Join(t.TempDir(), "config.yaml")

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs(append([]string{"--config", configFile}, args...))
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
	})

	err := rootCmd.ExecuteContext(context.Background())
	return out.String(), err
}

// resetFlags puts every flag of the command tree back to its default and
// marks it as not typed, since cobra keeps flag values between executions and
// the update commands send only the flags that were typed.
func resetFlags(cmd *cobra.Command) {
	reset := func(flag *pflag.Flag) {
		if slice, ok := flag.Value.(pflag.SliceValue); ok {
			_ = slice.Replace(nil)
		} else {
			_ = flag.Value.Set(flag.DefValue)
		}
		flag.Changed = false
	}
	cmd.Flags().VisitAll(reset)
	cmd.PersistentFlags().VisitAll(reset)
	for _, child := range cmd.Commands() {
		resetFlags(child)
	}
}

// assertContains fails the test for every expected string missing from out.
func assertContains(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("expected the output to contain %q but got:\n%s", want, out)
		}
	}
}

// assertNotContains fails the test for every string present in out.
func assertNotContains(t *testing.T, out string, unwanted ...string) {
	t.Helper()
	for _, s := range unwanted {
		if strings.Contains(out, s) {
			t.Errorf("expected the output not to contain %q but got:\n%s", s, out)
		}
	}
}

func TestCommandsNeedingTheServiceRequireIt(t *testing.T) {
	_, err := runCLI(t, "list", "biases")
	if err == nil || !strings.Contains(err.Error(), `"service"`) {
		t.Fatalf("expected an error naming the service flag but got %v", err)
	}
}

func TestCommandsReportAnUnreachableService(t *testing.T) {
	// Nothing listens on this port once the listener is closed, so the call
	// fails at the transport rather than at the server.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()

	for _, args := range [][]string{
		{"list", "biases"},
		{"get", "thought-record", "1"},
		{"delete", "bias", "1"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			if _, err := runCLI(t, append([]string{"--service", address}, args...)...); err == nil {
				t.Error("expected an error when the service cannot be reached")
			}
		})
	}
}

func TestServiceComesFromTheEnvironment(t *testing.T) {
	service := startTestService(t)

	// runCLI clears CBT_SERVICE, so set it after the reset by running the
	// binding directly: the flag was not typed, so the environment fills it.
	t.Setenv("CBT_SERVICE", service.address)
	t.Setenv("CBT_INSECURE", "true")
	t.Setenv("CBT_VERBOSE", "true")
	savedRootOpts := rootOpts
	t.Cleanup(func() { rootOpts = savedRootOpts })
	rootOpts = rootOptions{cfgFile: filepath.Join(t.TempDir(), "config.yaml")}
	opts := rootOptions{}
	initConfig()
	bindEnvironmentVariablesToRootOptions(&opts)

	if opts.serviceURI != service.address || !opts.allowInsecureConnection || !opts.verbose {
		t.Errorf("expected the options from the environment but got %+v", opts)
	}
}

func TestConnectionCredentialsMatchTheSecurityAsked(t *testing.T) {
	// requireSecureConnection decides; this checks the credentials follow.
	if protocol := getConnectionCredentials(true).Info().SecurityProtocol; protocol != "tls" {
		t.Errorf("expected TLS credentials but got %s", protocol)
	}
	if protocol := getConnectionCredentials(false).Info().SecurityProtocol; protocol != "insecure" {
		t.Errorf("expected insecure credentials but got %s", protocol)
	}
}
