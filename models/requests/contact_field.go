package requests

// CreateContactFieldRequest represents a request to create a contact field.
// A field's key and type never change.
type CreateContactFieldRequest struct {
	// Key is the field's name in a contact's attributes, such as
	// "plan_tier": lower-case letters, digits and underscores, starting with
	// a letter or an underscore. It cannot be a reserved key, another
	// field's key, another field's label in lower case with spaces as
	// underscores, or the key of a deleted field whose values are still
	// being removed.
	Key string `json:"key"`
	// Label is the field's name in the dashboard and in contact imports,
	// such as "Plan tier". Nil, or a pointer to "", makes the key the label.
	Label *string `json:"label,omitempty"`
	// Type is one of the common.ContactFieldType constants.
	Type string `json:"type"`
}

// UpdateContactFieldRequest represents the new label of a contact field. The
// key and the type of a field never change.
type UpdateContactFieldRequest struct {
	// Label is the field's name in the dashboard and in contact imports, with
	// the rules of CreateContactFieldRequest.Label. It cannot be empty.
	Label string `json:"label"`
}
