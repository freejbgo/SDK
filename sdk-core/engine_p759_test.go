//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestBootstrapCodesSetStateZeroP759(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		bodyFn   func(t *testing.T) string
		wantInit int
	}{
		{name: "HTTP170", body: `{"code":170}`, wantInit: 170},
		{name: "code0", body: `{"code":0}`, wantInit: 0},
		{name: "code150", bodyFn: func(t *testing.T) string {
			t.Helper()
			lp := tunnelTestLocalPort(t)
			return fmt.Sprintf(`{"code":150,"rules":[{"id":"a","localPort":%d,"nodePort":%d}],"accessPoints":[{"host":"n.example","dialAddr":"203.0.113.10","region":"r","spkiSha256":"ab"}]}`, lp, bootstrapStubNodePort)
		}, wantInit: 150},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetEngineGlobals(t)

			cert, caPEM, err := shieldExampleCert()
			if err != nil {
				t.Fatalf("cert: %v", err)
			}
			stubLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
			if err != nil {
				t.Fatalf("listen: %v", err)
			}
			t.Cleanup(func() { _ = stubLn.Close() })
			stubAddr := stubLn.Addr().String()
			responseBody := tc.body
			if tc.bodyFn != nil {
				responseBody = tc.bodyFn(t)
			}
			stub := &http.Server{
				ReadHeaderTimeout: 10 * time.Second,
				Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost || r.URL.Path != "/v1/session" {
						http.NotFound(w, r)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(responseBody))
				}),
			}
			go func() { _ = stub.Serve(stubLn) }()

			pool := x509.NewCertPool()
			if !pool.AppendCertsFromPEM(caPEM) {
				t.Fatal("append CA")
			}
			setBootstrapRoundTripperForTest(&http.Transport{
				TLSClientConfig: &tls.Config{
					RootCAs:    pool,
					ServerName: "shield.example",
				},
				DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
					return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
				},
			})

			setSessionURLForTest("https://shield.example/v1/session")

			got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
			if got != tc.wantInit {
				t.Fatalf("Init = %d, want %d", got, tc.wantInit)
			}
			wantState := 0
			if tc.wantInit == 150 {
				wantState = 150
			}
			if State() != wantState {
				t.Fatalf("State = %d, want %d", State(), wantState)
			}
		})
	}
}
