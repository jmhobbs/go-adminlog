package adminlog_test

import (
	"encoding/json"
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
	event, err := adminlog.ParseLogLine(`16:03:48 | Player "TestPlayer1"(id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=) is connected`)
	require.NoError(t, err)
	require.Equal(t, adminlog.Connect, event.Type)
	require.NotNil(t, event.Connect)

	assert.Equal(
		t,
		adminlog.ConnectEvent{
			Player: adminlog.Player{
				Name: "TestPlayer1",
				ID:   "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			},
		},
		*event.Connect)
	assert.Equal(t, adminlog.Time{Hour: 16, Minute: 3, Second: 48, Seq: 0}, event.Time)
}

func Test_ParseLogLine_Connect_SecondExample(t *testing.T) {
	event, err := adminlog.ParseLogLine(`16:05:50 | Player "TestPlayer2"(id=BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=) is connected`)
	require.NoError(t, err)
	require.Equal(t, adminlog.Connect, event.Type)
	require.NotNil(t, event.Connect)

	assert.Equal(
		t, adminlog.ConnectEvent{
			Player: adminlog.Player{
				Name: "TestPlayer2",
				ID:   "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=",
			},
		},
		*event.Connect,
	)
	assert.Equal(t, adminlog.Time{Hour: 16, Minute: 5, Second: 50, Seq: 0}, event.Time)
}

func Test_ParseLogLine_Disconnect(t *testing.T) {
	event, err := adminlog.ParseLogLine(`16:12:43 | Player "TestPlayer3"(id=CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC=) has been disconnected`)
	require.NoError(t, err)
	require.Equal(t, adminlog.Disconnect, event.Type)
	require.NotNil(t, event.Disconnect)

	assert.Equal(
		t,
		adminlog.DisconnectEvent{
			Player: adminlog.Player{
				Name: "TestPlayer3",
				ID:   "CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC=",
			},
		},
		*event.Disconnect,
	)
	assert.Equal(t, adminlog.Time{Hour: 16, Minute: 12, Second: 43, Seq: 0}, event.Time)
}

func Test_ParseLogLine_PositionUpdate(t *testing.T) {
	event, err := adminlog.ParseLogLine(`16:17:35 | Player "TestPlayer4" (id=DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD= pos=<7030.3, 11615.3, 581.0>)`)
	require.NoError(t, err)
	require.Equal(t, adminlog.PositionUpdate, event.Type)
	require.NotNil(t, event.PositionUpdate)

	assert.Equal(
		t,
		adminlog.PositionUpdateEvent{
			Player: adminlog.Player{
				Name: "TestPlayer4",
				ID:   "DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD=",
			},
			Position: adminlog.Position{
				X: 7030.3,
				Y: 11615.3,
				Z: 581.0,
			},
		},
		*event.PositionUpdate,
	)
	assert.Equal(t, adminlog.Time{Hour: 16, Minute: 17, Second: 35, Seq: 0}, event.Time)
}

func Test_ParseLogLine_PlayerHitPlayer(t *testing.T) {
	event, err := adminlog.ParseLogLine(`16:44:37 | Player "TestVictim" (id=EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE= pos=<7236.3, 11599.6, 324.5>)[HP: 64.7601] hit by Player "TestAttacker" (id=FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF= pos=<7269.5, 11622.9, 305.1>) into Torso(16) for 35.2399 damage (Bullet_308Win) with ESP-110 from 44.9601 meters`)
	require.NoError(t, err)
	require.Equal(t, adminlog.PlayerHitPlayer, event.Type)
	require.NotNil(t, event.PlayerHitPlayer)

	assert.Equal(
		t,
		adminlog.PlayerHitPlayerEvent{
			Victim: adminlog.Player{
				Name: "TestVictim",
				ID:   "EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE=",
			},
			VictimPosition: adminlog.Position{
				X: 7236.3,
				Y: 11599.6,
				Z: 324.5,
			},
			Dead: false,
			Attacker: adminlog.Player{
				Name: "TestAttacker",
				ID:   "FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF=",
			},
			AttackerPosition: adminlog.Position{
				X: 7269.5,
				Y: 11622.9,
				Z: 305.1,
			},
			Damage: 35.2399,
		},
		*event.PlayerHitPlayer,
	)
	assert.Equal(t, adminlog.Time{Hour: 16, Minute: 44, Second: 37, Seq: 0}, event.Time)
}

func Test_EventType_UnmarshalJSON(t *testing.T) {
	t.Run("valid connect", func(t *testing.T) {
		var eventType adminlog.EventType
		err := json.Unmarshal([]byte(`"CONNECT"`), &eventType)
		require.NoError(t, err)
		assert.Equal(t, adminlog.Connect, eventType)
	})

	t.Run("valid disconnect", func(t *testing.T) {
		var eventType adminlog.EventType
		err := json.Unmarshal([]byte(`"DISCONNECT"`), &eventType)
		require.NoError(t, err)
		assert.Equal(t, adminlog.Disconnect, eventType)
	})

	t.Run("valid position update", func(t *testing.T) {
		var eventType adminlog.EventType
		err := json.Unmarshal([]byte(`"POSITION_UPDATE"`), &eventType)
		require.NoError(t, err)
		assert.Equal(t, adminlog.PositionUpdate, eventType)
	})

	t.Run("valid player hit player", func(t *testing.T) {
		var eventType adminlog.EventType
		err := json.Unmarshal([]byte(`"PLAYER_HIT_PLAYER"`), &eventType)
		require.NoError(t, err)
		assert.Equal(t, adminlog.PlayerHitPlayer, eventType)
	})

	t.Run("invalid event type", func(t *testing.T) {
		var eventType adminlog.EventType
		err := json.Unmarshal([]byte(`"INVALID"`), &eventType)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid EventType")
	})

	t.Run("not a string", func(t *testing.T) {
		var eventType adminlog.EventType
		err := json.Unmarshal([]byte(`123`), &eventType)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "should be a string")
	})

	t.Run("invalid json", func(t *testing.T) {
		var eventType adminlog.EventType
		err := json.Unmarshal([]byte(`{invalid}`), &eventType)
		require.Error(t, err)
	})
}

func Test_EventType_MarshalJSON(t *testing.T) {
	t.Run("marshal connect", func(t *testing.T) {
		data, err := json.Marshal(adminlog.Connect)
		require.NoError(t, err)
		assert.Equal(t, `"CONNECT"`, string(data))
	})

	t.Run("marshal disconnect", func(t *testing.T) {
		data, err := json.Marshal(adminlog.Disconnect)
		require.NoError(t, err)
		assert.Equal(t, `"DISCONNECT"`, string(data))
	})

	t.Run("marshal position update", func(t *testing.T) {
		data, err := json.Marshal(adminlog.PositionUpdate)
		require.NoError(t, err)
		assert.Equal(t, `"POSITION_UPDATE"`, string(data))
	})

	t.Run("marshal player hit player", func(t *testing.T) {
		data, err := json.Marshal(adminlog.PlayerHitPlayer)
		require.NoError(t, err)
		assert.Equal(t, `"PLAYER_HIT_PLAYER"`, string(data))
	})
}

func Test_EventType_RoundTrip(t *testing.T) {
	eventTypes := []adminlog.EventType{
		adminlog.Connect,
		adminlog.Disconnect,
		adminlog.PositionUpdate,
		adminlog.PlayerHitPlayer,
	}

	for _, original := range eventTypes {
		t.Run(original.String(), func(t *testing.T) {
			data, err := json.Marshal(original)
			require.NoError(t, err)

			var unmarshaled adminlog.EventType
			err = json.Unmarshal(data, &unmarshaled)
			require.NoError(t, err)

			assert.Equal(t, original, unmarshaled)
		})
	}
}
