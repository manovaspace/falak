package testutil

import "github.com/google/uuid"

// OrgID is the organization id test fixtures use as their tenant. It is not a
// default tenant: production code reads DEFAULT_ORG_ID explicitly and never
// assumes an organization.
var OrgID = uuid.MustParse("461c9ad2-afef-4f6c-810c-0a828a51c23f")
