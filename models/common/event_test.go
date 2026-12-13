package common

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventNameFieldsEncodesNilAsAnEmptyObject(t *testing.T) {
	encoded, err := json.Marshal(EventNameFields(nil))
	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(encoded))
}

func TestEventNameFieldsEncodesASetMapAsItsObject(t *testing.T) {
	encoded, err := json.Marshal(EventNameFields{"total": EventFieldTypeNumber, "paid_at": EventFieldTypeDate})
	require.NoError(t, err)
	assert.JSONEq(t, `{"total":"number","paid_at":"date"}`, string(encoded))
}
