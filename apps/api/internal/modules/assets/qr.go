package assets

import "encoding/json"

// qrPayload is the JSON text encoded in an asset's tag QR label: the tag code
// and the org-relative path of the asset page.
type qrPayload struct {
	Code string `json:"code"`
	Path string `json:"path"`
}

// qrPayloadFor returns the QR label payload for an asset. It is a pure function
// of the asset's code and id, so it never depends on cost or site masking.
// The path is the web route of the asset page; the tenant host supplies the
// origin.
func qrPayloadFor(a Asset) string {
	b, err := json.Marshal(qrPayload{Code: a.Code, Path: "/assets/" + a.ID.String()})
	if err != nil {
		return ""
	}
	return string(b)
}
