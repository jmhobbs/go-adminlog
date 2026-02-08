package adminlog_test

import (
	"testing"

	"github.com/jmhobbs/go-adminlog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_TimeFromParts(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		time, err := adminlog.TimeFromParts("12", "34", "56")
		require.NoError(t, err)
		assert.Equal(t, 12, time.Hour)
		assert.Equal(t, 34, time.Minute)
		assert.Equal(t, 56, time.Second)
		assert.Equal(t, 0, time.Seq)
	})

	t.Run("invalid hour", func(t *testing.T) {
		_, err := adminlog.TimeFromParts("abc", "34", "56")
		require.Error(t, err)
	})

	t.Run("invalid minute", func(t *testing.T) {
		_, err := adminlog.TimeFromParts("12", "abc", "56")
		require.Error(t, err)
	})

	t.Run("invalid second", func(t *testing.T) {
		_, err := adminlog.TimeFromParts("12", "34", "abc")
		require.Error(t, err)
	})
}
