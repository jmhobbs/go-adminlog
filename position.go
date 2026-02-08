package adminlog

import (
	"encoding/json"
	"strconv"
)

type Position struct {
	X float64
	Y float64
	Z float64
}

func (p Position) MarshalJSON() ([]byte, error) {
	return json.Marshal([]float64{p.X, p.Y, p.Z})
}

func (p *Position) UnmarshalJSON(data []byte) error {
	coords := make([]float64, 3)
	err := json.Unmarshal(data, &coords)
	if err != nil {
		return err
	}
	p.X = coords[0]
	p.Y = coords[1]
	p.Z = coords[2]
	return nil
}

func PositionFromParts(x, y, z string) (*Position, error) {
	var (
		err      error
		position Position
	)
	position.X, err = strconv.ParseFloat(x, 64)
	if err != nil {
		return nil, err
	}
	position.Y, err = strconv.ParseFloat(y, 64)
	if err != nil {
		return nil, err
	}
	position.Z, err = strconv.ParseFloat(z, 64)
	if err != nil {
		return nil, err
	}
	return &position, nil
}
