package adminlog

import (
	"errors"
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

type Event struct {
	Type EventType
	Time Time
	Raw  string

	Connect         *ConnectEvent
	Disconnect      *DisconnectEvent
	PositionUpdate  *PositionUpdateEvent
	PlayerHitPlayer *PlayerHitPlayerEvent
}

var eventRegexp = regexp.MustCompile(`^([0-9]+):([0-9]+):([0-9]+) \| (.*)$`)

var (
	ErrInvalidLogLine = errors.New("invalid log line") // log line could not be parsed
	ErrSkipLine       = errors.New("skip line")        // no event for this type of log line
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

	if matches = playerConnectedRegexp.FindStringSubmatch(event.Raw); matches != nil {
		event.Type = Connect
		event.Connect = &ConnectEvent{
			Player: Player{
				Name: matches[1],
				ID:   matches[2],
			},
		}
	} else if matches = playerDisconnectedRegexp.FindStringSubmatch(event.Raw); matches != nil {
		event.Type = Disconnect
		event.Disconnect = &DisconnectEvent{
			Player: Player{
				Name: matches[1],
				ID:   matches[2],
			},
		}
	} else if matches = playerPositionRegexp.FindStringSubmatch(event.Raw); matches != nil {
		position, err := PositionFromParts(matches[3], matches[4], matches[5])
		if err != nil {
			return nil, err
		}
		event.Type = PositionUpdate
		event.PositionUpdate = &PositionUpdateEvent{
			Player: Player{
				Name: matches[1],
				ID:   matches[2],
			},
			Position: *position,
		}
	} else if matches = playerHitPlayerRegexp.FindStringSubmatch(event.Raw); matches != nil {
		victimPosition, err := PositionFromParts(matches[4], matches[5], matches[6])
		if err != nil {
			return nil, err
		}
		attackerPosition, err := PositionFromParts(matches[9], matches[10], matches[11])
		if err != nil {
			return nil, err
		}
		damage, err := strconv.ParseFloat(matches[12], 64)
		if err != nil {
			return nil, err
		}

		event.Type = PlayerHitPlayer
		event.PlayerHitPlayer = &PlayerHitPlayerEvent{
			Victim: Player{
				Name: matches[1],
				ID:   matches[3],
			},
			VictimPosition: *victimPosition,
			Dead:           matches[2] == "DEAD",
			Attacker: Player{
				Name: matches[7],
				ID:   matches[8],
			},
			AttackerPosition: *attackerPosition,
			Damage:           damage,
		}
	}

	return event, nil
}
