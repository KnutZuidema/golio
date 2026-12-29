// Package static provides methods to access static data and constant values used by the Riot API.
// These values will rarely be updated, only if e.g. a new season starts or a new game mode is added.
package static

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/sirupsen/logrus"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"
)

// Client provides access to static data provided by Riot
// data is fetched on the first call to each method and cached for further calls
type Client struct {
	logger logrus.FieldLogger
	client internal.Doer
	mu     sync.RWMutex
	cache  map[string]interface{}
}

// NewClient returns a new client
func NewClient(doer internal.Doer, logger logrus.FieldLogger) *Client {
	return &Client{
		logger: logger,
		client: doer,
		cache:  map[string]interface{}{},
	}
}

func getCachedSlice[T any](c *Client, key, endpoint string) ([]T, error) {
	unlock, toggle := internal.RWLockToggle(&c.mu)
	defer unlock()
	items, ok := c.cache[key].([]T)
	if !ok {
		toggle()
		if items, ok = c.cache[key].([]T); !ok {
			var fetched []T
			if err := c.getInto(endpoint, &fetched); err != nil {
				return nil, err
			}
			items = fetched
			c.cache[key] = items
		}
	}
	res := make([]T, len(items))
	copy(res, items)
	return res, nil
}

// GetSeasons returns static data for seasons
func (c *Client) GetSeasons() ([]Season, error) {
	return getCachedSlice[Season](c, "seasons", staticDataEndpointSeasons)
}

// GetSeason returns the season for the specified id or an error if no season for the id exists
func (c *Client) GetSeason(id int) (Season, error) {
	seasons, err := c.GetSeasons()
	if err != nil {
		return Season{}, err
	}
	for _, season := range seasons {
		if season.ID == id {
			return season, nil
		}
	}
	return Season{}, api.ErrNotFound
}

// GetQueues returns static data for queues
func (c *Client) GetQueues() ([]Queue, error) {
	return getCachedSlice[Queue](c, "queues", staticDataEndpointQueues)
}

// GetQueue returns the queue for the specified id or an error if no queue for the id exists
func (c *Client) GetQueue(id int) (Queue, error) {
	queues, err := c.GetQueues()
	if err != nil {
		return Queue{}, err
	}
	for _, queue := range queues {
		if queue.ID == id {
			return queue, nil
		}
	}
	return Queue{}, api.ErrNotFound
}

// GetMaps returns static data for maps
func (c *Client) GetMaps() ([]Map, error) {
	return getCachedSlice[Map](c, "maps", staticDataEndpointMaps)
}

// GetMap returns the map for the specified id or an error if no map for the id exists
func (c *Client) GetMap(id int) (Map, error) {
	mapps, err := c.GetMaps()
	if err != nil {
		return Map{}, err
	}
	for _, mapp := range mapps {
		if mapp.ID == id {
			return mapp, nil
		}
	}
	return Map{}, api.ErrNotFound
}

// GetGameModes returns static data for game modes
func (c *Client) GetGameModes() ([]GameMode, error) {
	return getCachedSlice[GameMode](c, "gameModes", staticDataEndpointGameModes)
}

// GetGameMode returns the game mode for the specified id or an error if no mode for the id exists
func (c *Client) GetGameMode(mode string) (GameMode, error) {
	modes, err := c.GetGameModes()
	if err != nil {
		return GameMode{}, err
	}
	for _, mo := range modes {
		if mo.Mode == mode {
			return mo, nil
		}
	}
	return GameMode{}, api.ErrNotFound
}

// GetGameTypes returns static data for game types
func (c *Client) GetGameTypes() ([]GameType, error) {
	return getCachedSlice[GameType](c, "gameTypes", staticDataEndpointGameTypes)
}

// GetGameType returns the game type for the specified id or an error if no type for the id exists
func (c *Client) GetGameType(typ string) (GameType, error) {
	types, err := c.GetGameTypes()
	if err != nil {
		return GameType{}, err
	}
	for _, mo := range types {
		if mo.Type == typ {
			return mo, nil
		}
	}
	return GameType{}, api.ErrNotFound
}

// ClearCaches clears caches for all methods
func (c *Client) ClearCaches() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = map[string]interface{}{}
}

func (c *Client) getInto(endpoint string, target interface{}) error {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	if resp.Body != nil {
		defer func() {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}()
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		apiErr, ok := api.StatusToError[resp.StatusCode]
		if !ok {
			apiErr = api.Error{
				Message:    "unknown error reason",
				StatusCode: resp.StatusCode,
			}
		}
		return apiErr
	}
	if resp.Body == nil {
		return fmt.Errorf("no response body")
	}
	return json.NewDecoder(resp.Body).Decode(target)
}
