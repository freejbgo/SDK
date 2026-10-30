package httpapi

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	sessionNodePortMin = 20000
	sessionNodePortMax = 20999
)

type sessionBootstrapNode struct {
	id            uuid.UUID
	host          string
	dialAddr      string
	dialAddr6     *string
	region        string
	spkiSha256    string
	listenPorts   []int
	lastHeartbeat time.Time
}

type sessionBootstrapRule struct {
	id        uuid.UUID
	localPort int
	nodePort  int
	createdAt time.Time
}

func validSessionListenPort(port int) bool {
	return port >= sessionNodePortMin && port <= sessionNodePortMax
}

func sessionPortListed(port int, ports []int) bool {
	for _, p := range ports {
		if p == port {
			return true
		}
	}
	return false
}

func sessionIntersectionCount(rules []sessionBootstrapRule, listenPorts []int) int {
	n := 0
	for _, rule := range rules {
		if validSessionListenPort(rule.nodePort) && sessionPortListed(rule.nodePort, listenPorts) {
			n++
		}
	}
	return n
}

func sessionReadyRules(rules []sessionBootstrapRule, listenPorts []int) []sessionBootstrapRule {
	out := make([]sessionBootstrapRule, 0, len(rules))
	for _, rule := range rules {
		if validSessionListenPort(rule.nodePort) && sessionPortListed(rule.nodePort, listenPorts) {
			out = append(out, rule)
		}
	}
	return out
}

func sessionNodeServesAllRules(node sessionBootstrapNode, ready []sessionBootstrapRule) bool {
	for _, rule := range ready {
		if !sessionPortListed(rule.nodePort, node.listenPorts) {
			return false
		}
	}
	return true
}

func loadSessionBootstrapRules(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) ([]sessionBootstrapRule, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, local_port, node_port, created_at
		FROM forward_rules
		WHERE instance_id = $1
		ORDER BY created_at ASC, id ASC
	`, instanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules := make([]sessionBootstrapRule, 0)
	for rows.Next() {
		var rule sessionBootstrapRule
		if err := rows.Scan(&rule.id, &rule.localPort, &rule.nodePort, &rule.createdAt); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func loadSessionQualifiedNodes(ctx context.Context, pool *pgxpool.Pool) ([]sessionBootstrapNode, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, host, host(dial_addr), region, spki_sha256, listen_ports, last_heartbeat_at,
			CASE WHEN dial_addr6 IS NULL THEN NULL::text ELSE host(dial_addr6) END
		FROM access_nodes
		WHERE trusted = true
		  AND gost_ok = true
		  AND last_heartbeat_at IS NOT NULL
		  AND now() - last_heartbeat_at <= interval '90 seconds'
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	nodes := make([]sessionBootstrapNode, 0)
	for rows.Next() {
		var (
			node sessionBootstrapNode
			d6   *string
		)
		if err := rows.Scan(
			&node.id, &node.host, &node.dialAddr, &node.region, &node.spkiSha256,
			&node.listenPorts, &node.lastHeartbeat, &d6,
		); err != nil {
			return nil, err
		}
		node.dialAddr6 = d6
		nodes = append(nodes, node)
	}
	return nodes, rows.Err()
}

func pickSessionAnchorNode(nodes []sessionBootstrapNode, rules []sessionBootstrapRule) (sessionBootstrapNode, []sessionBootstrapRule, bool) {
	var (
		bestNode  sessionBootstrapNode
		bestRules []sessionBootstrapRule
		found     bool
		bestCount int
	)
	for _, node := range nodes {
		count := sessionIntersectionCount(rules, node.listenPorts)
		if count == 0 {
			continue
		}
		if !found ||
			count > bestCount ||
			(count == bestCount && node.lastHeartbeat.After(bestNode.lastHeartbeat)) ||
			(count == bestCount && node.lastHeartbeat.Equal(bestNode.lastHeartbeat) &&
				strings.ToLower(node.id.String()) < strings.ToLower(bestNode.id.String())) {
			found = true
			bestCount = count
			bestNode = node
			bestRules = sessionReadyRules(rules, node.listenPorts)
		}
	}
	return bestNode, bestRules, found
}

func sortSessionAccessNodes(nodes []sessionBootstrapNode) {
	sort.SliceStable(nodes, func(i, j int) bool {
		a, b := nodes[i], nodes[j]
		if !a.lastHeartbeat.Equal(b.lastHeartbeat) {
			return a.lastHeartbeat.After(b.lastHeartbeat)
		}
		return strings.ToLower(a.id.String()) < strings.ToLower(b.id.String())
	})
}

func buildSessionAccessPoints(nodes []sessionBootstrapNode, ready []sessionBootstrapRule) []map[string]string {
	eligible := make([]sessionBootstrapNode, 0)
	for _, node := range nodes {
		if sessionNodeServesAllRules(node, ready) {
			eligible = append(eligible, node)
		}
	}
	sortSessionAccessNodes(eligible)

	points := make([]map[string]string, 0, len(eligible)*2)
	for _, node := range eligible {
		spki := strings.ToLower(node.spkiSha256)
		points = append(points, map[string]string{
			"host":       node.host,
			"dialAddr":   node.dialAddr,
			"region":     node.region,
			"spkiSha256": spki,
		})
		if node.dialAddr6 != nil && *node.dialAddr6 != "" {
			points = append(points, map[string]string{
				"host":       node.host,
				"dialAddr":   *node.dialAddr6,
				"region":     node.region,
				"spkiSha256": spki,
			})
		}
	}
	return points
}

func buildSessionRulesJSON(ready []sessionBootstrapRule) []map[string]any {
	out := make([]map[string]any, 0, len(ready))
	for _, rule := range ready {
		out = append(out, map[string]any{
			"id":        strings.ToLower(rule.id.String()),
			"localPort": rule.localPort,
			"nodePort":  rule.nodePort,
		})
	}
	return out
}
