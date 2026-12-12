package internal

import (
	"context"
	"errors"
	"net"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// fakeServerStream is a grpc.ServerStream carrying only a context, which is
// all the stream interceptors read.
type fakeServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (f *fakeServerStream) Context() context.Context {
	return f.ctx
}

// userFromStream returns a stream handler recording the user the interceptor
// injected, and failing with handlerErr.
func userFromStream(got *uint, handlerErr error) grpc.StreamHandler {
	return func(_ any, stream grpc.ServerStream) error {
		*got, _ = stream.Context().Value(contextKeyUser{}).(uint)
		return handlerErr
	}
}

// useTestMeter registers the application metrics on a meter read by a manual
// reader, for the duration of the test.
func useTestMeter(t *testing.T) *sdkmetric.ManualReader {
	t.Helper()
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })

	metrics, err := NewMetrics(provider.Meter(meterName))
	if err != nil {
		t.Fatalf("failed to register the metrics: %v", err)
	}
	saved := appMetrics
	appMetrics = metrics
	t.Cleanup(func() { appMetrics = saved })
	return reader
}

// counterTotals returns the data points of the named counter, keyed by the
// value of the given attribute.
func counterTotals(t *testing.T, reader *sdkmetric.ManualReader, name string, key attribute.Key) map[string]int64 {
	t.Helper()
	var data metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &data); err != nil {
		t.Fatalf("failed to collect the metrics: %v", err)
	}
	totals := map[string]int64{}
	for _, scope := range data.ScopeMetrics {
		for _, m := range scope.Metrics {
			if m.Name != name {
				continue
			}
			sum, ok := m.Data.(metricdata.Sum[int64])
			if !ok {
				t.Fatalf("expected %s to be an int64 sum but got %T", name, m.Data)
			}
			for _, point := range sum.DataPoints {
				value, _ := point.Attributes.Value(key)
				totals[value.AsString()] += point.Value
			}
		}
	}
	return totals
}

func TestDummyStreamInterceptorInjectsTheLocalUser(t *testing.T) {
	var got uint
	stream := &fakeServerStream{ctx: context.Background()}

	if err := DummyStreamAuthenticationInterceptor(nil, stream, &grpc.StreamServerInfo{}, userFromStream(&got, nil)); err != nil {
		t.Fatalf("expected the interceptor to succeed but got %v", err)
	}
	if got != dummyUserID {
		t.Errorf("expected user %d but got %d", dummyUserID, got)
	}
}

func TestTailscaleStreamInterceptor(t *testing.T) {
	handlerErr := errors.New("handler failed")

	tests := []struct {
		name     string
		ctx      context.Context
		lookup   *fakeIdentityLookup
		handler  error
		wantCode codes.Code
		wantUser bool
	}{
		{name: "known caller", ctx: contextWithPeer("100.64.0.1"), lookup: &fakeIdentityLookup{loginName: "alex@example.com"}, wantUser: true},
		{name: "handler fails", ctx: contextWithPeer("100.64.0.1"), lookup: &fakeIdentityLookup{loginName: "alex@example.com"}, handler: handlerErr, wantUser: true},
		{name: "unknown caller", ctx: contextWithPeer("100.64.0.1"), lookup: &fakeIdentityLookup{err: errors.New("no such node")}, wantCode: codes.Unauthenticated},
		{name: "missing peer", ctx: context.Background(), lookup: &fakeIdentityLookup{loginName: "alex@example.com"}, wantCode: codes.Internal},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reader := useTestMeter(t)
			interceptor := NewTailscaleAuthenticationInterceptor(newInterceptorTestDB(t), test.lookup)

			var got uint
			err := interceptor.InterceptStream(nil, &fakeServerStream{ctx: test.ctx}, &grpc.StreamServerInfo{}, userFromStream(&got, test.handler))

			switch {
			case test.handler != nil:
				if !errors.Is(err, test.handler) {
					t.Errorf("expected the handler error but got %v", err)
				}
			case test.wantCode != codes.OK:
				if status.Code(err) != test.wantCode {
					t.Errorf("expected %v but got %v", test.wantCode, err)
				}
			default:
				if err != nil {
					t.Errorf("expected no error but got %v", err)
				}
			}
			if test.wantUser && got == 0 {
				t.Error("expected the handler to see the resolved user")
			}

			wantResult := "success"
			if err != nil {
				wantResult = "failure"
			}
			if totals := counterTotals(t, reader, "cbt.auth.attempts", attrAuthResult); totals[wantResult] != 1 || len(totals) != 1 {
				t.Errorf("expected one %s auth attempt but got %v", wantResult, totals)
			}
		})
	}
}

func TestTailscaleInterceptorRecordsAFailingHandler(t *testing.T) {
	reader := useTestMeter(t)
	interceptor := NewTailscaleAuthenticationInterceptor(newInterceptorTestDB(t), &fakeIdentityLookup{loginName: "alex@example.com"})
	handlerErr := errors.New("handler failed")

	_, err := interceptor.Intercept(contextWithPeer("100.64.0.2"), nil, &grpc.UnaryServerInfo{}, func(context.Context, any) (any, error) {
		return nil, handlerErr
	})
	if !errors.Is(err, handlerErr) {
		t.Fatalf("expected the handler error to be returned but got %v", err)
	}
	if totals := counterTotals(t, reader, "cbt.auth.attempts", attrAuthResult); totals["failure"] != 1 {
		t.Errorf("expected a failed auth attempt but got %v", totals)
	}
}

// unparsableAddr is a peer address without a port.
type unparsableAddr struct{}

func (unparsableAddr) Network() string { return "tcp" }
func (unparsableAddr) String() string  { return "not-an-address" }

func TestCallerIPAddressRejectsAnAddressWithoutAPort(t *testing.T) {
	ctx := peer.NewContext(context.Background(), &peer.Peer{Addr: unparsableAddr{}})
	if _, err := callerIPAddress(ctx); status.Code(err) != codes.Internal {
		t.Errorf("expected Internal but got %v", err)
	}
}

func TestCallerIPAddressReadsThePeer(t *testing.T) {
	ctx := peer.NewContext(context.Background(), &peer.Peer{Addr: &net.TCPAddr{IP: net.ParseIP("100.64.0.3"), Port: 1}})
	got, err := callerIPAddress(ctx)
	if err != nil || got != "100.64.0.3" {
		t.Errorf("expected 100.64.0.3 but got %q, %v", got, err)
	}
}

func TestDummyInterceptorRecordsAuthAttempts(t *testing.T) {
	reader := useTestMeter(t)

	ok := func(context.Context, any) (any, error) { return "response", nil }
	failing := func(context.Context, any) (any, error) { return nil, errors.New("failed") }

	if resp, err := DummyAuthenticationInterceptor(context.Background(), nil, &grpc.UnaryServerInfo{}, ok); err != nil || resp != "response" {
		t.Fatalf("expected the handler's response but got %v, %v", resp, err)
	}
	if _, err := DummyAuthenticationInterceptor(context.Background(), nil, &grpc.UnaryServerInfo{}, failing); err == nil {
		t.Fatal("expected the handler's error")
	}

	totals := counterTotals(t, reader, "cbt.auth.attempts", attrAuthResult)
	if totals["success"] != 1 || totals["failure"] != 1 {
		t.Errorf("expected one success and one failure but got %v", totals)
	}
}

func TestRecordingHelpersRecordOnTheMeter(t *testing.T) {
	reader := useTestMeter(t)
	ctx := context.Background()

	recordCreated(ctx, recordTypeThoughtRecord)
	recordCreated(ctx, recordTypeThoughtRecord)
	recordCreated(ctx, recordTypeFormulation)
	recordChallengeLatency(ctx, 12)
	// A negative latency can only come from a clock adjustment.
	recordChallengeLatency(ctx, -1)

	created := counterTotals(t, reader, "cbt.records.created", attrRecordType)
	if created[recordTypeThoughtRecord] != 2 || created[recordTypeFormulation] != 1 {
		t.Errorf("unexpected records created %v", created)
	}

	var data metricdata.ResourceMetrics
	if err := reader.Collect(ctx, &data); err != nil {
		t.Fatal(err)
	}
	var observations uint64
	for _, scope := range data.ScopeMetrics {
		for _, m := range scope.Metrics {
			if histogram, ok := m.Data.(metricdata.Histogram[float64]); ok && m.Name == "cbt.challenge.latency" {
				for _, point := range histogram.DataPoints {
					observations += point.Count
				}
			}
		}
	}
	if observations != 1 {
		t.Errorf("expected only the non-negative latency to be recorded but got %d observations", observations)
	}
}

func TestErrorLoggingInterceptorPassesThroughTheHandlerResult(t *testing.T) {
	handlerErr := status.Error(codes.NotFound, "thought record not found: 1")

	resp, err := ErrorLoggingInterceptor(context.Background(), "request", &grpc.UnaryServerInfo{FullMethod: "/record.RecordService/GetThoughtRecord"},
		func(context.Context, any) (any, error) { return nil, handlerErr })
	if resp != nil || status.Code(err) != codes.NotFound {
		t.Errorf("expected the handler's error unchanged but got %v, %v", resp, err)
	}

	resp, err = ErrorLoggingInterceptor(context.Background(), "request", &grpc.UnaryServerInfo{FullMethod: "/record.RecordService/ListBiases"},
		func(context.Context, any) (any, error) { return "response", nil })
	if resp != "response" || err != nil {
		t.Errorf("expected the handler's response unchanged but got %v, %v", resp, err)
	}
}

func TestSetupOTelIsANoOpWhenDisabled(t *testing.T) {
	t.Setenv("OTEL_SDK_DISABLED", "true")

	shutdown, err := SetupOTel(context.Background())
	if err != nil {
		t.Fatalf("expected no error but got %v", err)
	}
	if shutdown == nil {
		t.Fatal("expected a shutdown function even when disabled")
	}
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("expected the shutdown to succeed but got %v", err)
	}
}

func TestGCPResourceAttributes(t *testing.T) {
	t.Run("outside GCP", func(t *testing.T) {
		t.Setenv("GOOGLE_CLOUD_PROJECT", "")
		t.Setenv("GOOGLE_CLOUD_REGION", "")
		if attrs := gcpResourceAttributes(); len(attrs) != 0 {
			t.Errorf("expected no attributes but got %v", attrs)
		}
	})

	t.Run("on GCP", func(t *testing.T) {
		t.Setenv("GOOGLE_CLOUD_PROJECT", "my-project")
		t.Setenv("GOOGLE_CLOUD_REGION", "asia-east1")
		set := attribute.NewSet(gcpResourceAttributes()...)

		want := map[attribute.Key]string{
			semconv.CloudProviderKey:  semconv.CloudProviderGCP.Value.AsString(),
			semconv.CloudAccountIDKey: "my-project",
			"gcp.project_id":          "my-project",
			semconv.CloudRegionKey:    "asia-east1",
		}
		for key, value := range want {
			if got, ok := set.Value(key); !ok || got.AsString() != value {
				t.Errorf("expected %s=%s but got %v", key, value, got.AsString())
			}
		}
	})
}
