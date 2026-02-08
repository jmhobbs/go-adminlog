package adminlog

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type EventType uint8

const (
	Connect EventType = iota
	Disconnect
	PositionUpdate
	PlayerHitPlayer
)

var eventTypeMap = map[EventType]string{
	Connect:         "CONNECT",
	Disconnect:      "DISCONNECT",
	PositionUpdate:  "POSITION_UPDATE",
	PlayerHitPlayer: "PLAYER_HIT_PLAYER",
}

func (t EventType) String() string {
	return eventTypeMap[t]
}

func (t EventType) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

func (t *EventType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("EventType should be a string, got %s", data)
	}

	for k, v := range eventTypeMap {
		if v == s {
			*t = k
			return nil
		}
	}
	return fmt.Errorf("invalid EventType: %s", s)
}

type Event struct {
	Type EventType `json:"type"`
	Time Time      `json:"time"`
	Raw  string    `json:"raw"`

	Connect         *ConnectEvent         `json:"connect,omitempty"`
	Disconnect      *DisconnectEvent      `json:"disconnect,omitempty"`
	PositionUpdate  *PositionUpdateEvent  `json:"position_update,omitempty"`
	PlayerHitPlayer *PlayerHitPlayerEvent `json:"player_hit_player,omitempty"`
}

func (e *Event) ParseSubtype() error {
	if e.ParseConnect() {
		return nil
	}

	if e.ParseDisconnect() {
		return nil
	}

	ok, err := e.ParsePositionUpdate()
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	ok, err = e.ParsePlayerHitPlayer()
	if err != nil {
		return err
	}
	if ok {
		return nil
	}

	return ErrSkipLine
}

type ConnectEvent struct {
	Player Player
}

func (e *Event) ParseConnect() bool {
	if matches := playerConnectedRegexp.FindStringSubmatch(e.Raw); matches != nil {
		e.Type = Connect
		e.Connect = &ConnectEvent{
			Player: Player{
				Name: matches[1],
				ID:   matches[2],
			},
		}
		return true
	}
	return false
}

type DisconnectEvent struct {
	Player Player
}

func (e *Event) ParseDisconnect() bool {
	if matches := playerDisconnectedRegexp.FindStringSubmatch(e.Raw); matches != nil {
		e.Type = Disconnect
		e.Disconnect = &DisconnectEvent{
			Player: Player{
				Name: matches[1],
				ID:   matches[2],
			},
		}
		return true
	}
	return false
}

type PositionUpdateEvent struct {
	Player   Player
	Position Position
}

func (e *Event) ParsePositionUpdate() (bool, error) {
	if matches := playerPositionRegexp.FindStringSubmatch(e.Raw); matches != nil {
		position, err := PositionFromParts(matches[3], matches[4], matches[5])
		if err != nil {
			return false, err
		}
		e.Type = PositionUpdate
		e.PositionUpdate = &PositionUpdateEvent{
			Player: Player{
				Name: matches[1],
				ID:   matches[2],
			},
			Position: *position,
		}
		return true, nil
	}
	return false, nil
}

type PlayerHitPlayerEvent struct {
	Victim           Player
	VictimPosition   Position
	Dead             bool
	Attacker         Player
	AttackerPosition Position
	Damage           float64
}

func (e *Event) ParsePlayerHitPlayer() (bool, error) {
	if matches := playerHitPlayerRegexp.FindStringSubmatch(e.Raw); matches != nil {
		victimPosition, err := PositionFromParts(matches[4], matches[5], matches[6])
		if err != nil {
			return false, err
		}
		attackerPosition, err := PositionFromParts(matches[9], matches[10], matches[11])
		if err != nil {
			return false, err
		}
		damage, err := strconv.ParseFloat(matches[12], 64)
		if err != nil {
			return false, err
		}

		e.Type = PlayerHitPlayer
		e.PlayerHitPlayer = &PlayerHitPlayerEvent{
			Victim: Player{
				Name: matches[1],
				ID:   matches[3],
			},
			VictimPosition: *victimPosition,
			Dead:           matches[2] != "",
			Attacker: Player{
				Name: matches[7],
				ID:   matches[8],
			},
			AttackerPosition: *attackerPosition,
			Damage:           damage,
		}
		return true, nil
	}
	return false, nil
}

var (
	eventRegexp              = regexp.MustCompile(`^([0-9]+):([0-9]+):([0-9]+) \| (.*)$`)
	playerConnectedRegexp    = regexp.MustCompile(`Player "(.*)"\(id=([-_A-Za-z0-9=]*)\) is connected$`)
	playerDisconnectedRegexp = regexp.MustCompile(`Player "(.*)"\(id=([-_A-Za-z0-9=]*)\) has been disconnected$`)
	playerPositionRegexp     = regexp.MustCompile(`Player "(.*)" \(id=([-_A-Za-z0-9=]*) pos=<([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+)>\)$`)
	playerHitPlayerRegexp    = regexp.MustCompile(`Player "(.*?)" (\(DEAD\) )?\(id=([-_A-Za-z0-9=]*) pos=<([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+)>\).*hit by Player "(.*?)" \(id=([-_A-Za-z0-9=]*) pos=<([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+)>\).* for ([0-9]+\.[0-9]+) damage`)
)

func ParseLogLine(line string) (*Event, error) {
	if line == "" || strings.HasPrefix(line, "*******") || strings.HasPrefix(line, "AdminLog") {
		return nil, ErrSkipLine
	}

	matches := eventRegexp.FindStringSubmatch(line)
	if matches == nil {
		return nil, ErrInvalidLogLine
	}

	if strings.HasPrefix(matches[4], "#####") {
		return nil, ErrSkipLine
	}

	time, err := TimeFromParts(matches[1], matches[2], matches[3])
	if err != nil {
		return nil, err
	}

	event := &Event{
		Time: *time,
		Raw:  matches[4],
	}

	err = event.ParseSubtype()
	if err != nil {
		return nil, err
	}

	return event, nil
}
