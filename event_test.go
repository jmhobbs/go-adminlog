package adminlog_test

import (
	"testing"

	"github.com/jmhobbs/go-adminlog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ParseLogLine_SkipLines(t *testing.T) {
	skipLines := []string{
		"",
		"******************************************************************************",
		"AdminLog started on 2026-02-05 at 16:02:04",
		"16:07:37 | #####",
	}

	for _, line := range skipLines {
		_, err := adminlog.ParseLogLine(line)
		require.ErrorIs(t, adminlog.ErrSkipLine, err)
	}
}

func Test_ParseLogLine_Connect(t *testing.T) {
	event, err := adminlog.ParseLogLine(`16:03:48 | Player "DayZPlayer"(id=c9RJJKp7N5H-7Ev0LH9ikHsraLgTLbEIV1BDAE5YbcM=) is connected`)
	require.NoError(t, err)
	require.Equal(t, adminlog.Connect, event.Type)
	require.NotNil(t, event.Connect)
	assert.Equal(t, "DayZPlayer", event.Connect.Player.Name)
	assert.Equal(t, "c9RJJKp7N5H-7Ev0LH9ikHsraLgTLbEIV1BDAE5YbcM=", event.Connect.Player.ID)
}
