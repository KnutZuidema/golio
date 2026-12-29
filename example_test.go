package golio_test

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio"
	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/riot/lol"
)

// Example demonstrates the quickstart flow against the live Riot Games and Data Dragon APIs.
// It has no Output comment so `go test` compiles it without making network calls.
func Example() {
	client := golio.NewClient("API KEY",
		golio.WithRegion(api.RegionEuropeWest),
		golio.WithLogger(logrus.New().WithField("foo", "bar")))

	account, err := client.Riot.Account.GetByRiotID("GameName", "EUW")
	if err != nil {
		log.Fatal(err)
	}
	summoner, err := client.Riot.LoL.Summoner.GetByPUUID(account.Puuid)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s#%s is a level %d summoner\n", account.GameName, account.TagLine, summoner.SummonerLevel)

	champion, err := client.DataDragon.GetChampion("Ashe")
	if err != nil {
		log.Fatal(err)
	}
	mastery, err := client.Riot.LoL.ChampionMastery.GetByPUUID(account.Puuid, champion.Key)
	if err != nil {
		fmt.Printf("%s#%s has no mastery entry on %s\n", account.GameName, account.TagLine, champion.Name)
	} else {
		fmt.Printf("%s#%s has mastery level %d with %d points on %s\n",
			account.GameName, account.TagLine, mastery.ChampionLevel, mastery.ChampionPoints, champion.Name)
	}

	challengers, err := client.Riot.LoL.League.GetChallenger(lol.QueueRankedSolo)
	if err != nil {
		log.Fatal(err)
	}
	rank1 := challengers.GetRank(0)
	fmt.Printf("Rank 1 player (%s) has %d league points\n", rank1.PUUID, rank1.LeaguePoints)
}

type rewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (rt rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	cp := req.Clone(req.Context())
	cp.URL.Scheme = rt.target.Scheme
	cp.URL.Host = rt.target.Host
	return rt.base.RoundTrip(cp)
}

func TestQuickstart(t *testing.T) {
	routes := map[string]string{
		"/realms/euw.json":                                                              `{"v":"14.1.1","l":"en_US"}`,
		"/cdn/14.1.1/data/en_US/champion.json":                                          `{"data":{"Ashe":{"id":"Ashe","key":"22","name":"Ashe"}}}`,
		"/cdn/14.1.1/data/en_US/champion/Ashe.json":                                     `{"data":{"Ashe":{"id":"Ashe","key":"22","name":"Ashe","lore":"Iceborn warmother."}}}`,
		"/riot/account/v1/accounts/by-riot-id/GameName/EUW":                             `{"puuid":"puuid-123","gameName":"GameName","tagLine":"EUW"}`,
		"/lol/summoner/v4/summoners/by-puuid/puuid-123":                                 `{"puuid":"puuid-123","summonerLevel":120}`,
		"/lol/champion-mastery/v4/champion-masteries/by-puuid/puuid-123/by-champion/22": `{"puuid":"puuid-123","championId":22,"championLevel":7,"championPoints":50000}`,
		"/lol/league/v4/challengerleagues/by-queue/RANKED_SOLO_5x5":                     `{"entries":[{"puuid":"rank1-puuid","leaguePoints":1500}]}`,
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, body)
	}))
	defer srv.Close()

	target, err := url.Parse(srv.URL)
	require.NoError(t, err)

	httpClient := &http.Client{
		Transport: rewriteTransport{target: target, base: srv.Client().Transport},
	}
	client := golio.NewClient("API KEY",
		golio.WithRegion(api.RegionEuropeWest),
		golio.WithClient(httpClient))

	account, err := client.Riot.Account.GetByRiotID("GameName", "EUW")
	require.NoError(t, err)
	assert.Equal(t, "GameName", account.GameName)
	assert.Equal(t, "EUW", account.TagLine)
	assert.Equal(t, "puuid-123", account.Puuid)

	summoner, err := client.Riot.LoL.Summoner.GetByPUUID(account.Puuid)
	require.NoError(t, err)
	assert.Equal(t, 120, summoner.SummonerLevel)

	champion, err := client.DataDragon.GetChampion("Ashe")
	require.NoError(t, err)
	assert.Equal(t, "Ashe", champion.Name)
	assert.Equal(t, "22", champion.Key)

	mastery, err := client.Riot.LoL.ChampionMastery.GetByPUUID(account.Puuid, champion.Key)
	require.NoError(t, err)
	assert.Equal(t, 7, mastery.ChampionLevel)
	assert.Equal(t, 50000, mastery.ChampionPoints)

	challengers, err := client.Riot.LoL.League.GetChallenger(lol.QueueRankedSolo)
	require.NoError(t, err)
	rank1 := challengers.GetRank(0)
	assert.Equal(t, "rank1-puuid", rank1.PUUID)
	assert.Equal(t, 1500, rank1.LeaguePoints)
}
