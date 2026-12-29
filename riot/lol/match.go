package lol

import (
	"fmt"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/KnutZuidema/golio/internal"
)

// MatchClient provides methods for the match endpoints of the League of Legends API.
type MatchClient struct {
	c *internal.Client
}

// MatchListOptions providing additional options for List
type MatchListOptions struct {
	// Filter the list of match ids by a specific queue id. This filter is mutually inclusive
	// of the type filter meaning any match ids returned must match both the queue and type filters.
	Queue *int
	// Filter the list of match ids by the type of match. This filter is mutually inclusive of
	// the queue filter meaning any match ids returned must match both the queue and type
	// filters. (see static.GameType.Type).
	Type string

	// Filter the list of matches by start and/or end time. The matchlist started storing timestamps
	// on June 16th, 2021. Any matches played before June 16th, 2021 won't be included in the results
	// if the StartTime filter is set.
	StartTime, EndTime time.Time
}

func (mo *MatchListOptions) buildParam() string {
	var param string
	if mo.Queue != nil {
		param += "&queue=" + fmt.Sprint(*mo.Queue)
	}
	if mo.Type != "" {
		param += "&type=" + mo.Type
	}
	if !mo.StartTime.IsZero() {
		param += "&startTime=" + fmt.Sprint(mo.StartTime.Unix())
	}
	if !mo.EndTime.IsZero() {
		param += "&endTime=" + fmt.Sprint(mo.EndTime.Unix())
	}
	return param
}

// Get returns a match specified by its ID
func (m *MatchClient) Get(id string) (*Match, error) {
	logger := m.logger().WithField("method", "Get")
	var match *Match
	if err := m.c.Regional().GetInto(fmt.Sprintf(endpointGetMatch, id), &match); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return match, nil
}

// List returns  a list of match ids by puuid
func (m *MatchClient) List(puuid string, start, count int, options ...*MatchListOptions) (
	[]string, error,
) {
	logger := m.logger().WithField("method", "List")
	var matches []string
	endpoint := fmt.Sprintf(endpointGetMatchIDs, puuid, start, count)
	if len(options) != 0 && options[0] != nil {
		endpoint += options[0].buildParam()
	}
	if err := m.c.Regional().GetInto(endpoint, &matches); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return matches, nil
}

// MatchStreamValue value returned by ListStream, containing either a reference to a match or an error
type MatchStreamValue struct {
	MatchID string
	Error   error
}

// ListStream returns all matches played on this account as a stream, requesting new until there are no
// more new games
func (m *MatchClient) ListStream(puuid string, options ...*MatchListOptions) <-chan MatchStreamValue {
	logger := m.logger().WithField("method", "ListStream")
	cMatches := make(chan MatchStreamValue, 100)

	// Copy the first input option (the only one List inspects) to prevent caller modification while streaming.
	var opts []*MatchListOptions
	if len(options) > 0 && options[0] != nil {
		newOpt := *options[0]
		if options[0].Queue != nil {
			queue := *options[0].Queue
			newOpt.Queue = &queue
		}
		opts = []*MatchListOptions{&newOpt}
	}
	go func() {
		defer close(cMatches)
		start := 0
		for {
			matches, err := m.List(puuid, start, 100, opts...)
			if err != nil {
				logger.Debug(err)
				cMatches <- MatchStreamValue{Error: err}
				return
			}
			for _, match := range matches {
				cMatches <- MatchStreamValue{MatchID: match}
			}
			if len(matches) < 100 {
				return
			}
			start += 100
		}
	}()
	return cMatches
}

// GetTimeline returns the timeline for the given match
// NOTE: timelines are not available for every match
// TODO: update to v5 when struct is documented
func (m *MatchClient) GetTimeline(id string) (*MatchTimeline, error) {
	logger := m.logger().WithField("method", "GetTimeline")
	var timeline MatchTimeline
	if err := m.c.Regional().GetInto(fmt.Sprintf(endpointGetMatchTimeline, id), &timeline); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return &timeline, nil
}

func (m *MatchClient) logger() log.FieldLogger {
	return m.c.Logger().WithField("category", "match")
}
