// Package httpapi implements the Shield control plane REST API.
package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// New returns an HTTP handler for the control API.
func New(pool *pgxpool.Pool, rdb *redis.Client) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.QueryRow(r.Context(), "SELECT 1").Scan(new(int)); err != nil {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("unavailable"))
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /v1/auth/login", handleLogin(pool, rdb))
	mux.HandleFunc("POST /v1/auth/register", handleRegister(pool, rdb))
	mux.HandleFunc("POST /v1/auth/logout", handleLogout(rdb))
	mux.HandleFunc("POST /v1/auth/password", handleChangePassword(pool, rdb))
	mux.HandleFunc("POST /v1/auth/forgot-password", handlePostForgotPassword(pool, rdb))
	mux.HandleFunc("POST /v1/auth/reset-password", handlePostResetPasswordToken(pool, rdb))
	mux.HandleFunc("POST /v1/auth/verify-email", handlePostVerifyEmail(pool, rdb))
	mux.HandleFunc("POST /v1/operator/backup/run", handlePostOperatorBackupRun(pool, rdb))
	mux.HandleFunc("GET /v1/auth/session", handleSessionWhoami(rdb))
	mux.HandleFunc("GET /v1/sdk/package/info", handleGetSDKPackageInfo(pool, rdb))
	mux.HandleFunc("POST /v1/sdk/package/download-ticket", handlePostSDKPackageDownloadTicket(rdb))
	mux.HandleFunc("GET /v1/sdk/package", handleGetSDKPackage(rdb))
	mux.HandleFunc("POST /v1/operator/sdk/repack", handlePostOperatorSDKRepack(pool, rdb))
	mux.HandleFunc("GET /v1/branding", handleGetBranding(pool))
	mux.HandleFunc("GET /v1/branding/logo", handleGetBrandingLogo(pool))
	mux.HandleFunc("GET /v1/branding/favicon", handleGetBrandingFavicon(pool))
	mux.HandleFunc("GET /v1/operator/customers", handleGetOperatorCustomers(pool, rdb))
	mux.HandleFunc("POST /v1/operator/customers", handlePostOperatorCustomers(pool, rdb))
	mux.HandleFunc("PATCH /v1/operator/customers/{id}", handlePatchOperatorCustomer(pool, rdb))
	mux.HandleFunc("POST /v1/operator/customers/{id}/password", handlePostOperatorCustomerPassword(pool, rdb))
	mux.HandleFunc("DELETE /v1/operator/customers/{id}", handleDeleteOperatorCustomer(pool, rdb))
	mux.HandleFunc("POST /v1/operator/customers/{id}/impersonate", handlePostOperatorCustomerImpersonate(pool, rdb))
	mux.HandleFunc("GET /v1/operator/alerts", handleGetOperatorAlerts(pool, rdb))
	mux.HandleFunc("POST /v1/operator/alerts/webhook-test", handlePostOperatorAlertsWebhookTest(pool, rdb))
	mux.HandleFunc("GET /v1/operator/audit", handleGetOperatorAudit(pool, rdb))
	mux.HandleFunc("GET /v1/operator/usage", handleGetOperatorUsage(pool, rdb))
	mux.HandleFunc("GET /v1/operator/usage/export.csv", handleGetOperatorUsageExport(pool, rdb))
	mux.HandleFunc("GET /v1/operator/instances", handleGetOperatorInstances(pool, rdb))
	mux.HandleFunc("GET /v1/operator/instances/{id}", handleGetOperatorInstance(pool, rdb))
	mux.HandleFunc("DELETE /v1/operator/instances/{id}", handleDeleteOperatorInstance(pool, rdb))
	mux.HandleFunc("PATCH /v1/operator/instances/{id}", handlePatchOperatorInstance(pool, rdb))
	mux.HandleFunc("POST /v1/operator/instances/{id}/disable", handlePostOperatorInstanceDisable(pool, rdb))
	mux.HandleFunc("POST /v1/operator/instances/{id}/enable", handlePostOperatorInstanceEnable(pool, rdb))
	mux.HandleFunc("GET /v1/operator/instances/{id}/keys", handleGetOperatorInstanceKeys(pool, rdb))
	mux.HandleFunc("POST /v1/operator/instances/{id}/keys", handlePostOperatorInstanceKeys(pool, rdb))
	mux.HandleFunc("POST /v1/operator/instances/{id}/keys/{keyId}/revoke", handlePostOperatorRevokeInstanceKey(pool, rdb))
	mux.HandleFunc("GET /v1/operator/instances/{id}/rules", handleGetOperatorInstanceRules(pool, rdb))
	mux.HandleFunc("POST /v1/operator/instances/{id}/rules", handlePostOperatorInstanceRules(pool, rdb))
	mux.HandleFunc("PUT /v1/operator/instances/{id}/rules/{ruleId}", handlePutOperatorInstanceRule(pool, rdb))
	mux.HandleFunc("DELETE /v1/operator/instances/{id}/rules/{ruleId}", handleDeleteOperatorInstanceRule(pool, rdb))
	mux.HandleFunc("GET /v1/operator/instances/{id}/ip-access/session", handleGetOperatorInstanceSessionIPAccess(pool, rdb))
	mux.HandleFunc("PUT /v1/operator/instances/{id}/ip-access/session", handlePutOperatorInstanceSessionIPAccess(pool, rdb))
	mux.HandleFunc("GET /v1/operator/instances/{id}/ip-access/node-ingress", handleGetOperatorInstanceNodeIngressIPAccess(pool, rdb))
	mux.HandleFunc("PUT /v1/operator/instances/{id}/ip-access/node-ingress", handlePutOperatorInstanceNodeIngressIPAccess(pool, rdb))
	mux.HandleFunc("POST /v1/operator/customers/{customerId}/instances", handlePostOperatorCustomerInstance(pool, rdb))
	mux.HandleFunc("GET /v1/operator/node-groups", handleGetOperatorNodeGroups(pool, rdb))
	mux.HandleFunc("POST /v1/operator/node-groups", handlePostOperatorNodeGroups(pool, rdb))
	mux.HandleFunc("GET /v1/operator/nodes", handleGetOperatorNodes(pool, rdb))
	mux.HandleFunc("POST /v1/operator/nodes", handlePostOperatorNodes(pool, rdb))
	mux.HandleFunc("PATCH /v1/operator/nodes/{id}", handlePatchOperatorNode(pool, rdb))
	mux.HandleFunc("DELETE /v1/operator/nodes/{id}", handleDeleteOperatorNode(pool, rdb))
	mux.HandleFunc("POST /v1/operator/nodes/{id}/trust", handlePostOperatorNodeTrust(pool, rdb))
	mux.HandleFunc("POST /v1/operator/nodes/{id}/untrust", handlePostOperatorNodeUntrust(pool, rdb))
	mux.HandleFunc("POST /v1/node/heartbeat", handlePostNodeHeartbeat(pool, rdb))
	mux.HandleFunc("POST /v1/session", handlePostSession(pool, rdb))
	mux.HandleFunc("POST /v1/session/release", handlePostSessionRelease(pool, rdb))
	mux.HandleFunc("GET /v1/operator/settings", handleGetOperatorSettings(pool, rdb))
	mux.HandleFunc("PUT /v1/operator/settings", handlePutOperatorSettings(pool, rdb))
	mux.HandleFunc("PATCH /v1/operator/settings", handlePatchOperatorSettings(pool, rdb))
	mux.HandleFunc("PUT /v1/operator/settings/logo", handlePutOperatorLogo(pool, rdb))
	mux.HandleFunc("PUT /v1/operator/settings/favicon", handlePutOperatorFavicon(pool, rdb))
	mux.HandleFunc("DELETE /v1/instances/{id}", handleDeleteInstance(pool, rdb))
	mux.HandleFunc("POST /v1/instances/{id}/disable", handleDisableInstance(pool, rdb))
	mux.HandleFunc("POST /v1/instances/{id}/enable", handleEnableInstance(pool, rdb))
	mux.HandleFunc("GET /v1/instances/{id}", handleGetInstance(pool, rdb))
	mux.HandleFunc("GET /v1/instances", handleGetInstances(pool, rdb))
	mux.HandleFunc("POST /v1/instances", handlePostInstances(pool, rdb))
	mux.HandleFunc("GET /v1/instances/{id}/keys", handleGetInstanceKeys(pool, rdb))
	mux.HandleFunc("POST /v1/instances/{id}/keys/{keyId}/revoke", handleRevokeInstanceKey(pool, rdb))
	mux.HandleFunc("POST /v1/instances/{id}/keys", handlePostInstanceKeys(pool, rdb))
	mux.HandleFunc("GET /v1/instances/{id}/rules", handleGetInstanceRules(pool, rdb))
	mux.HandleFunc("POST /v1/instances/{id}/rules", handlePostInstanceRules(pool, rdb))
	mux.HandleFunc("PUT /v1/instances/{id}/rules/{ruleId}", handlePutInstanceRule(pool, rdb))
	mux.HandleFunc("DELETE /v1/instances/{id}/rules/{ruleId}", handleDeleteInstanceRule(pool, rdb))
	mux.HandleFunc("GET /v1/instances/{id}/ip-access/session", handleGetCustomerInstanceSessionIPAccess(pool, rdb))
	mux.HandleFunc("PUT /v1/instances/{id}/ip-access/session", handlePutCustomerInstanceSessionIPAccess(pool, rdb))
	mux.HandleFunc("GET /v1/instances/{id}/ip-access/node-ingress", handleGetCustomerInstanceNodeIngressIPAccess(pool, rdb))
	mux.HandleFunc("PUT /v1/instances/{id}/ip-access/node-ingress", handlePutCustomerInstanceNodeIngressIPAccess(pool, rdb))
	mux.HandleFunc("GET /v1/ip-access/geo-catalog", handleGetCustomerIPAccessGeoCatalog(pool, rdb))
	mux.HandleFunc("GET /v1/operator/security/ip-access", handleGetOperatorIPAccess(pool, rdb))
	mux.HandleFunc("PUT /v1/operator/security/ip-access", handlePutOperatorIPAccess(pool, rdb))
	mux.HandleFunc("GET /v1/operator/security/ip-access/geo-catalog", handleGetOperatorIPAccessGeoCatalog(pool, rdb))
	return wrapIPAccessControl(pool, mux)
}

const (
	controlShutdownGrace      = 30 * time.Second
	controlReadHeaderTimeout  = 10 * time.Second
	controlReadTimeout        = 60 * time.Second
	controlWriteTimeout       = 60 * time.Second
	controlIdleTimeout        = 2 * time.Minute
)

// NewControlServer builds an http.Server with production timeouts for the control API.
func NewControlServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: controlReadHeaderTimeout,
		ReadTimeout:       controlReadTimeout,
		WriteTimeout:      controlWriteTimeout,
		IdleTimeout:       controlIdleTimeout,
	}
}

// ListenAndServe starts the control HTTP server on addr.
func ListenAndServe(ctx context.Context, addr string, pool *pgxpool.Pool, rdb *redis.Client) error {
	srv := NewControlServer(addr, New(pool, rdb))
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), controlShutdownGrace)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()
	err := srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
