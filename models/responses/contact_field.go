package responses

// ContactField represents a contact field of the account. Contacts hold its
// values in their attributes, under its key.
type ContactField struct {
	Object string `json:"object"`
	// Key is the field's name in a contact's attributes, in segment and
	// automation conditions as "attributes.<key>", and in emails. It never
	// changes.
	Key string `json:"key"`
	// Label is the field's name in the dashboard and in contact imports.
	Label string `json:"label"`
	// Type is one of the common.ContactFieldType constants. It never
	// changes.
	Type string `json:"type"`
}

// ContactFieldsResponse represents all the contact fields of the account.
type ContactFieldsResponse struct {
	Object string         `json:"object"`
	Data   []ContactField `json:"data"`
}
