// Package account provides methods for accessing the Riot Account API.
package account

import "github.com/KnutZuidema/golio/internal"

// Client pools all methods for endpoints of the Riot Account API.
type Client struct {
	c *internal.Client
}

// NewClient returns a new instance of a Riot Account client.
func NewClient(base *internal.Client) *Client {
	return &Client{
		base,
	}
}
