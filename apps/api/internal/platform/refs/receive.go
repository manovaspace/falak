package refs

import (
	"fmt"

	"github.com/google/uuid"
)

// receiveNamespace is the UUIDv5 namespace for receive request ids. It is fixed
// forever: changing it would give a replayed event a new request id and so a
// second receive.
var receiveNamespace = uuid.MustParse("6f1d2b7e-3c4a-5d8e-9f01-a2b3c4d5e6f7")

// ReceiveRequestID is the deterministic request id of one bill-first receive
// allocation (ADR-082): a UUIDv5 of org, bill, bill line and allocation index.
// Finance stores it on the allocation and inventory uses it for the receive batch,
// so either side can recompute it and a replayed event cannot record stock twice.
func ReceiveRequestID(orgID, expenseID, lineID uuid.UUID, allocationIndex int) uuid.UUID {
	name := fmt.Sprintf("%s|%s|%s|%d", orgID, expenseID, lineID, allocationIndex)
	return uuid.NewSHA1(receiveNamespace, []byte(name))
}
