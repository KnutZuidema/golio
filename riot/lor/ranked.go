package lor

import "github.com/KnutZuidema/golio/internal"

// RankedClient provides methods for the ranked endpoints of the Legends of Runeterra API.
type RankedClient struct {
	c *internal.Client
}

type leaderboardResponse struct {
	Players []*Player `json:"players"`
}

// GetMasters returns all players currently in the Master tier for the region.
func (c *RankedClient) GetMasters() ([]*Player, error) {
	var resp leaderboardResponse
	if err := c.c.Regional().GetInto(endpointGetMaster, &resp); err != nil {
		return nil, err
	}
	return resp.Players, nil
}
