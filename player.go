package adminlog

import "regexp"

type Player struct {
	Name string
	ID   string
}

type ConnectEvent struct {
	Player Player
}

type DisconnectEvent struct {
	Player Player
}

type PositionUpdateEvent struct {
	Player   Player
	Position Position
}

type PlayerHitPlayerEvent struct {
	Victim           Player
	VictimPosition   Position
	Dead             bool
	Attacker         Player
	AttackerPosition Position
	Damage           float64
}

var (
	playerConnectedRegexp    = regexp.MustCompile(`Player "(.*)"\(id=([-_A-Za-z0-9=]*)\) is connected$`)
	playerDisconnectedRegexp = regexp.MustCompile(`Player "(.*)"\(id=([-_A-Za-z0-9=]*)\) has been disconnected$`)
	playerPositionRegexp     = regexp.MustCompile(`Player "(.*)" \(id=([-_A-Za-z0-9=]*) pos=<([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+)>\)$`)
	playerHitPlayerRegexp    = regexp.MustCompile(`Player "(.*?)" (\(DEAD\) )?\(id=([-_A-Za-z0-9=]*) pos=<([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+)>\).*hit by Player "(.*?)" \(id=([-_A-Za-z0-9=]*) pos=<([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+), ([0-9]+\.[0-9]+)>\).* for ([0-9]+\.[0-9]+) damage`)
)
