package ahasend

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFloat64ReturnsAPointerToItsValue(t *testing.T) {
	value := Float64(1.5)

	require.NotNil(t, value)
	assert.Equal(t, 1.5, *value)
}
