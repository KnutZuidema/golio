package golio_test

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/sirupsen/logrus"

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

func Example_mockClient() {
	mux := http.NewServeMux()
	mux.HandleFunc("/realms/euw.json", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"v":"14.1.1","l":"en_US"}`)
	})
	mux.HandleFunc("/cdn/14.1.1/data/en_US/champion.json", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"data":{"Ashe":{"id":"Ashe","key":"22","name":"Ashe"}}}`)
	})
	mux.HandleFunc("/cdn/14.1.1/data/en_US/champion/Ashe.json", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"data":{"Ashe":{"id":"Ashe","key":"22","name":"Ashe","lore":"Iceborn warmother."}}}`)
	})
	mux.HandleFunc("/riot/account/v1/accounts/by-riot-id/GameName/EUW", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"puuid":"puuid-123","gameName":"GameName","tagLine":"EUW"}`)
	})
	mux.HandleFunc("/lol/summoner/v4/summoners/by-puuid/puuid-123", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"puuid":"puuid-123","summonerLevel":120}`)
	})
	mux.HandleFunc("/lol/champion-mastery/v4/champion-masteries/by-puuid/puuid-123/by-champion/22", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"puuid":"puuid-123","championId":22,"championLevel":7,"championPoints":50000}`)
	})
	mux.HandleFunc("/lol/league/v4/challengerleagues/by-queue/RANKED_SOLO_5x5", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"entries":[{"puuid":"rank1-puuid","leaguePoints":1500}]}`)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	target, err := url.Parse(srv.URL)
	if err != nil {
		log.Fatal(err)
	}
	httpClient := &http.Client{
		Transport: rewriteTransport{target: target, base: srv.Client().Transport},
	}
	client := golio.NewClient("API KEY",
		golio.WithRegion(api.RegionEuropeWest),
		golio.WithClient(httpClient))

	account, err := client.Riot.Account.GetByRiotID("GameName", "EUW")
	if err != nil {
		log.Fatal(err)
	}
	summoner, err := client.Riot.LoL.Summoner.GetByPUUID(account.Puuid)
	if err != nil {
		log.Fatal(err)
	}
	champion, err := client.DataDragon.GetChampion("Ashe")
	if err != nil {
		log.Fatal(err)
	}
	mastery, err := client.Riot.LoL.ChampionMastery.GetByPUUID(account.Puuid, champion.Key)
	if err != nil {
		log.Fatal(err)
	}
	challengers, err := client.Riot.LoL.League.GetChallenger(lol.QueueRankedSolo)
	if err != nil {
		log.Fatal(err)
	}
	rank1 := challengers.GetRank(0)

	fmt.Printf("%s#%s is a level %d summoner\n", account.GameName, account.TagLine, summoner.SummonerLevel)
	fmt.Printf("%s#%s has mastery level %d with %d points on %s\n",
		account.GameName, account.TagLine, mastery.ChampionLevel, mastery.ChampionPoints, champion.Name)
	fmt.Printf("Rank 1 player (%s) has %d league points\n", rank1.PUUID, rank1.LeaguePoints)

	// Output:
	// GameName#EUW is a level 120 summoner
	// GameName#EUW has mastery level 7 with 50000 points on Ashe
	// Rank 1 player (rank1-puuid) has 1500 league points
}
