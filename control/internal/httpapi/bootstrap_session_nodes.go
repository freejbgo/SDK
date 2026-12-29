package httpapi

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/nodedial"
)

const (
	sessionNodePortMin = 20000
	sessionNodePortMax = 20999
)

type sessionBootstrapNode struct {
	id            uuid.UUID
	host          string
	dialAddrs     []string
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

func loadSessionQualifiedNodes(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) ([]sessionBootstrapNode, error) {
	rows, err := pool.Query(ctx, `
		SELECT n.id, n.host, n.region, n.spki_sha256, n.listen_ports, n.last_heartbeat_at
		FROM access_nodes n
		INNER JOIN node_groups ng ON ng.id = n.node_group_id
		INNER JOIN instances i ON i.id = $1
		WHERE n.trusted = true
		  AND n.gost_ok = true
		  AND n.last_heartbeat_at IS NOT NULL
		  AND now() - n.last_heartbeat_at <= interval '90 seconds'
		  AND (
		    ng.shared = true
		    OR (i.node_group_id IS NOT NULL AND n.node_group_id = i.node_group_id)
		  )
	`, instanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	nodes := make([]sessionBootstrapNode, 0)
	var nodeIDs []uuid.UUID
	for rows.Next() {
		var node sessionBootstrapNode
		if err := rows.Scan(
			&node.id, &node.host, &node.region, &node.spkiSha256,
			&node.listenPorts, &node.lastHeartbeat,
		); err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
		nodeIDs = append(nodeIDs, node.id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	dialMap, err := nodedial.DialAddrsByNodeID(ctx, pool, nodeIDs)
	if err != nil {
		return nil, err
	}
	for i := range nodes {
		nodes[i].dialAddrs = dialMap[nodes[i].id]
	}
	return nodes, nil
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

	points := make([]map[string]string, 0)
	for _, node := range eligible {
		spki := strings.ToLower(node.spkiSha256)
		for _, dial := range node.dialAddrs {
			if dial == "" {
				continue
			}
			points = append(points, map[string]string{
				"host":       node.host,
				"dialAddr":   dial,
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