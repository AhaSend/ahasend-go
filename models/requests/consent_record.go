package requests

// GetConsentRecordsParams represents the filter and pagination cursors
// accepted by the consent records endpoint. After and Before cannot be
// combined.
type GetConsentRecordsParams struct {
	Limit  *int32
	After  *string
	Before *string
	// Email finds the records of one whole address. It is trimmed and
	// lowercased before it is compared, and "" filters nothing.
	Email *string
}
