package account

import (
	"fmt"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"

	log "github.com/sirupsen/logrus"
)

// GetByPUUID returns the account matching the PUUID
func (ac *Client) GetByPUUID(puuid string) (*Account, error) {
	logger := ac.logger().WithField("method", "GetByPUUID")
	var account Account

	if err := ac.regionalClient().GetInto(
		fmt.Sprintf(endpointGetByPUUID, puuid),
		&account,
	); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return &account, nil
}

// GetByRiotID returns the account matching the riot id
func (ac *Client) GetByRiotID(gameName, tagLine string) (*Account, error) {
	logger := ac.logger().WithField("method", "GetByRiotID")
	var account Account

	if err := ac.regionalClient().GetInto(
		fmt.Sprintf(endpointGetByRiotID, gameName, tagLine),
		&account,
	); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return &account, nil
}

// regionalClient routes account-v1 requests via a regional host without mutating ac.c.
// Riot's account-v1 API only accepts americas, asia, and europe, so SEA regions route to asia.
func (ac *Client) regionalClient() *internal.Client {
	c := ac.c.Regional()
	if api.Route(c.Region) == api.RouteSEA {
		return c.WithRoute(api.RouteAsia)
	}
	return c
}

func (ac *Client) logger() log.FieldLogger {
	return ac.c.Logger().WithField("category", "account")
}
