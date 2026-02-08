package adminlog

import "strconv"

type Time struct {
	Hour   int
	Minute int
	Second int
	Seq    int
}

func TimeFromParts(hour, minute, second string) (*Time, error) {
	var (
		err  error
		time Time
	)
	time.Hour, err = strconv.Atoi(hour)
	if err != nil {
		return nil, err
	}
	time.Minute, err = strconv.Atoi(minute)
	if err != nil {
		return nil, err
	}
	time.Second, err = strconv.Atoi(second)
	if err != nil {
		return nil, err
	}

	return &time, nil
}
