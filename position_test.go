package adminlog_test

import (
	"testing"

	"github.com/jmhobbs/go-adminlog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_PositionFromParts(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		position, err := adminlog.PositionFromParts("12.34", "56.78", "90.12")
		require.NoError(t, err)
		assert.Equal(t, 12.34, position.X)
		assert.Equal(t, 56.78, position.Y)
		assert.Equal(t, 90.12, position.Z)
	})

	t.Run("invalid x", func(t *testing.T) {
		_, err := adminlog.PositionFromParts("abc", "56.78", "90.12")
		require.Error(t, err)
	})

	t.Run("invalid y", func(t *testing.T) {
		_, err := adminlog.PositionFromParts("12.34", "abc", "90.12")
		require.Error(t, err)
	})

	t.Run("invalid z", func(t *testing.T) {
		_, err := adminlog.PositionFromParts("12.34", "56.78", "abc")
		require.Error(t, err)
	})
}
