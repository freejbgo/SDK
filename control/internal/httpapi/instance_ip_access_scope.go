package httpapi

import "shield/control/internal/ipaccess"

// Instance IP table scope (session vs node player ingress).
const (
	instanceIPScopeSession     = "session"
	instanceIPScopeNodeIngress = "node_ingress"
)

type instanceIPScopeConfig struct {
	instanceModeCol string
	platformScope   string
	auditAction     string
}

func instanceIPScopeConfigFor(scope string) (instanceIPScopeConfig, bool) {
	switch scope {
	case instanceIPScopeSession:
		return instanceIPScopeConfig{
			instanceModeCol: "ip_access_session_mode",
			platformScope:   ipaccess.ScopeSession,
			auditAction:     "instance.ip_access.session",
		}, true
	case instanceIPScopeNodeIngress:
		return instanceIPScopeConfig{
			instanceModeCol: "ip_access_node_ingress_mode",
			platformScope:   ipaccess.ScopeNodeIngress,
			auditAction:     "instance.ip_access.node_ingress",
		}, true
	default:
		return instanceIPScopeConfig{}, false
	}
}