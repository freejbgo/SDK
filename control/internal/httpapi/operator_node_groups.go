package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/nodegroup"
)

type operatorNodeGroupJSON struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Shared bool   `json:"shared"`
}

func handleGetOperatorNodeGroups(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}
		rows, err := pool.Query(r.Context(), `
			SELECT id, name, shared FROM node_groups ORDER BY shared DESC, name ASC
		`)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()
		items := make([]operatorNodeGroupJSON, 0)
		for rows.Next() {
			var id uuid.UUID
			var name string
			var shared bool
			if err := rows.Scan(&id, &name, &shared); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			items = append(items, operatorNodeGroupJSON{
				ID:     strings.ToLower(id.String()),
				Name:   name,
				Shared: shared,
			})
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
	}
}

func handlePostOperatorNodeGroups(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}
		var body struct {
			Name string `json:"name"`
		}
		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		name := strings.TrimSpace(body.Name)
		if name == "" || utf8.RuneCountInString(name) > 64 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if strings.EqualFold(name, "public") {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		id := uuid.New()
		err := pool.QueryRow(r.Context(), `
			INSERT INTO node_groups (id, name, shared) VALUES ($1, $2, false)
			RETURNING id
		`, id, name).Scan(&id)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				writeJSONError(w, http.StatusConflict, "name_taken", "name taken")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(operatorNodeGroupJSON{
			ID:     strings.ToLower(id.String()),
			Name:   name,
			Shared: false,
		})
	}
}

func resolveNodeGroupID(ctx context.Context, pool *pgxpool.Pool, raw string) (uuid.UUID, error) {
	groupID, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, err
	}
	var shared bool
	err = pool.QueryRow(ctx, `SELECT shared FROM node_groups WHERE id = $1`, groupID).Scan(&shared)
	if err != nil {
		return uuid.Nil, err
	}
	_ = shared
	return groupID, nil
}

func validateDedicatedNodeGroup(ctx context.Context, pool *pgxpool.Pool, groupID uuid.UUID) bool {
	if groupID == nodegroup.PublicGroupID {
		return false
	}
	var shared bool
	if err := pool.QueryRow(ctx, `SELECT shared FROM node_groups WHERE id = $1`, groupID).Scan(&shared); err != nil {
		return false
	}
	return !shared
}