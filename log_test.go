package adminlog

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Log_TimeParse(t *testing.T) {
	reader := strings.NewReader(`16:03:48 | Player "DayZPlayer"(id=c) is connected`)
	l, err := New(reader)
	require.NoError(t, err)
	require.Len(t, l.Events, 1)
	assert.Equal(t, Time{16, 3, 48, 0}, l.Events[0].Time)
}

func Test_Log_TimeSeqIncrement(t *testing.T) {
	reader := strings.NewReader(`16:03:48 | Player "DayZPlayer"(id=c) is connected
16:03:48 | Player "Another"(id=d) is connected
16:03:49 | Player "Third"(id=e) is connected`)

	l, err := New(reader)
	require.NoError(t, err)
	require.Len(t, l.Events, 3)
	assert.Equal(t, 0, l.Events[0].Time.Seq)
	assert.Equal(t, 1, l.Events[1].Time.Seq)
	assert.Equal(t, 0, l.Events[2].Time.Seq)
}
