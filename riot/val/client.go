// Package val provides methods for accessing the Valorant API.
package val

import "github.com/KnutZuidema/golio/internal"

// Client pools all methods for endpoints of the Valorant API.
type Client struct {
	Content *ContentClient
	Status  *StatusClient
	Ranked  *RankedClient
	Match   *MatchClient
}

// NewClient returns a new instance of a Valorant client.
func NewClient(base *internal.Client) *Client {
	return &Client{
		Content: &ContentClient{c: base},
		Status:  &StatusClient{c: base},
		Ranked:  &RankedClient{c: base},
		Match:   &MatchClient{c: base},
	}
}
