package refs

import (
	"fmt"

	"github.com/google/uuid"
)

// assetDraftNamespace is the UUIDv5 namespace for draft asset ids. It is fixed
// forever: changing it would give a re-emitted bill line new draft ids and so
// duplicate drafts.
var assetDraftNamespace = uuid.MustParse("3a9c7e1d-5b2f-5c4e-8d6a-0f1e2d3c4b5a")

// AssetDraftID is the deterministic id of one draft asset created from a bill
// line (manovaspace/falak#624): a UUIDv5 of org, bill line and unit index. The
// assets module stores it as the primary key of the draft, so a replayed or
// re-emitted event cannot create a second draft for the same unit.
func AssetDraftID(orgID, lineID uuid.UUID, unitIndex int) uuid.UUID {
	name := fmt.Sprintf("%s|%s|%d", orgID, lineID, unitIndex)
	return uuid.NewSHA1(assetDraftNamespace, []byte(name))
}
