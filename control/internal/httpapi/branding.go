package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type brandingResponse struct {
	ProductName           string `json:"productName"`
	BrowserTitle          string `json:"browserTitle"`
	CustomerConsoleTitle  string `json:"customerConsoleTitle"`
	OperatorConsoleTitle  string `json:"operatorConsoleTitle"`
	Footer                string `json:"footer"`
	ShowVersion           bool   `json:"showVersion"`
	Timezone              string `json:"timezone"`
	LogoURL               string `json:"logoUrl"`
	FaviconURL            string `json:"faviconUrl"`
	RegistrationEnabled         bool `json:"registrationEnabled"`
	EmailVerificationRequired bool `json:"emailVerificationRequired"`
}

func handleGetBranding(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}

		var out brandingResponse
		err := pool.QueryRow(r.Context(),
			`SELECT product_name, browser_title, customer_console_title, operator_console_title, show_version, footer, timezone, registration_enabled, email_verification_required
			 FROM system_settings WHERE id = 1`,
		).Scan(
			&out.ProductName,
			&out.BrowserTitle,
			&out.CustomerConsoleTitle,
			&out.OperatorConsoleTitle,
			&out.ShowVersion,
			&out.Footer,
			&out.Timezone,
			&out.RegistrationEnabled,
			&out.EmailVerificationRequired,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		out.LogoURL = "/v1/branding/logo"
		out.FaviconURL = "/v1/branding/favicon"

		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}
