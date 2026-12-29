package nodegroup

import "github.com/google/uuid"

// PublicGroupID is the shared pool all instances may use (migration 005).
var PublicGroupID = uuid.MustParse("00000000-0000-4000-8000-000000000001")