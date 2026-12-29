package lol

import (
	"fmt"

	log "github.com/sirupsen/logrus"

	"github.com/KnutZuidema/golio/internal"
)

// ChampionMasteryClient provides methods for the champion mastery endpoints of the
// League of Legends API.
type ChampionMasteryClient struct {
	c *internal.Client
}

// List returns information about masteries for the summoner with the given ID
//
// Deprecated: Use ListByPUUID instead.
func (c *ChampionMasteryClient) List(summonerID string) ([]*ChampionMastery, error) {
	logger := c.logger().WithField("method", "List")
	var masteries []*ChampionMastery
	if err := c.c.GetInto(
		fmt.Sprintf(endpointGetChampionMasteries, summonerID),
		&masteries,
	); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return masteries, nil
}

// ListByPUUID returns information about masteries for the player with the given PUUID
func (c *ChampionMasteryClient) ListByPUUID(puuid string) ([]*ChampionMastery, error) {
	logger := c.logger().WithField("method", "ListByPUUID")
	var masteries []*ChampionMastery
	if err := c.c.GetInto(
		fmt.Sprintf(endpointGetChampionMasteriesByPUUID, puuid),
		&masteries,
	); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return masteries, nil
}

// ListTopByPUUID returns top champion mastery entries for the player with the given PUUID.
// When count is greater than 0, it is sent as the count query parameter; otherwise the query is omitted.
func (c *ChampionMasteryClient) ListTopByPUUID(puuid string, count int) ([]*ChampionMastery, error) {
	logger := c.logger().WithField("method", "ListTopByPUUID")
	endpoint := fmt.Sprintf(endpointGetChampionMasteriesTopByPUUID, puuid)
	if count > 0 {
		endpoint = fmt.Sprintf("%s?count=%d", endpoint, count)
	}
	var masteries []*ChampionMastery
	if err := c.c.GetInto(endpoint, &masteries); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return masteries, nil
}

// Get returns information about the mastery of the champion with the given ID the summoner with the
// given ID has
//
// Deprecated: Use GetByPUUID instead.
func (c *ChampionMasteryClient) Get(summonerID, championID string) (*ChampionMastery, error) {
	logger := c.logger().WithField("method", "Get")
	var mastery *ChampionMastery
	if err := c.c.GetInto(
		fmt.Sprintf(endpointGetChampionMastery, summonerID, championID),
		&mastery,
	); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return mastery, nil
}

// GetByPUUID returns information about the mastery of the champion with the given ID for the
// player with the given PUUID
func (c *ChampionMasteryClient) GetByPUUID(puuid, championID string) (*ChampionMastery, error) {
	logger := c.logger().WithField("method", "GetByPUUID")
	var mastery *ChampionMastery
	if err := c.c.GetInto(
		fmt.Sprintf(endpointGetChampionMasteryByPUUID, puuid, championID),
		&mastery,
	); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return mastery, nil
}

// GetTotal returns the accumulated mastery score of all champions played by the summoner with the
// given ID
//
// Deprecated: Use GetTotalByPUUID instead.
func (c *ChampionMasteryClient) GetTotal(summonerID string) (int, error) {
	logger := c.logger().WithField("method", "GetTotal")
	var score int
	if err := c.c.GetInto(fmt.Sprintf(endpointGetChampionMasteryTotalScore, summonerID), &score); err != nil {
		logger.Debug(err)
		return 0, err
	}
	return score, nil
}

// GetTotalByPUUID returns the accumulated mastery score of all champions played by the player
// with the given PUUID
func (c *ChampionMasteryClient) GetTotalByPUUID(puuid string) (int, error) {
	logger := c.logger().WithField("method", "GetTotalByPUUID")
	var score int
	if err := c.c.GetInto(fmt.Sprintf(endpointGetChampionMasteryTotalScoreByPUUID, puuid), &score); err != nil {
		logger.Debug(err)
		return 0, err
	}
	return score, nil
}

func (c *ChampionMasteryClient) logger() log.FieldLogger {
	return c.c.Logger().WithField("category", "champion mastery")
}
