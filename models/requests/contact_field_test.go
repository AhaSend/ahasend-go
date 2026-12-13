package requests

import (
	"encoding/json"
	"testing"

	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateContactFieldRequestWithoutALabelSendsNone(t *testing.T) {
	encoded, err := json.Marshal(CreateContactFieldRequest{Key: "plan_tier", Type: common.ContactFieldTypeString})
	require.NoError(t, err)
	assert.JSONEq(t, `{"key":"plan_tier","type":"string"}`, string(encoded))
}
