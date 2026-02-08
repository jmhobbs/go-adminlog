package adminlog

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

type Log struct {
	Events []*Event `json:"events"`
}

func New(in io.Reader) (*Log, error) {
	log := Log{}

	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		event, err := ParseLogLine(scanner.Text())
		if err != nil {
			fmt.Fprintln(os.Stderr, "error parsing log line:", err)
		} else {
			// update Seq if same time as the last event
			if len(log.Events) > 0 &&
				log.Events[len(log.Events)-1].Time.Hour == event.Time.Hour &&
				log.Events[len(log.Events)-1].Time.Minute == event.Time.Minute &&
				log.Events[len(log.Events)-1].Time.Second == event.Time.Second {
				event.Time.Seq = log.Events[len(log.Events)-1].Time.Seq + 1
			}
			log.Events = append(log.Events, event)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return &log, nil
}
