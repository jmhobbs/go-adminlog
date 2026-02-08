package adminlog

import "strconv"

type Position struct {
	X float64
	Y float64
	Z float64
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
