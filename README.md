[![Go Reference](https://pkg.go.dev/badge/github.com/KnutZuidema/golio.svg)](https://pkg.go.dev/github.com/KnutZuidema/golio)
[![CI](https://github.com/KnutZuidema/golio/actions/workflows/ci.yml/badge.svg)](https://github.com/KnutZuidema/golio/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/KnutZuidema/golio)](https://goreportcard.com/report/github.com/KnutZuidema/golio)

# Golio

Golio is a wrapper for the Riot Games API, Data Dragon, and static data services.
It is written purely in Go and provides idiomatic access to all API endpoints.

## Installation

Requires **Go 1.22+**:

```bash
go get github.com/KnutZuidema/golio
```

## Supported APIs

- **Account** (`client.Riot.Account`) — account-v1 lookups by Riot ID or PUUID
- **League of Legends** (`client.Riot.LoL`) — Challenge, Champion, ChampionMastery, League, Match, Spectator, Status, Summoner, ThirdPartyCode, Tournament
- **Teamfight Tactics** (`client.Riot.TFT`) — League, Match, Spectator, Status, Summoner
- **Valorant** (`client.Riot.Val`) — Content, Match, Ranked, Status
- **Legends of Runeterra** (`client.Riot.LoR`) — Ranked
- **Data Dragon** (`client.DataDragon`) — champions, items, profile icons, summoner spells, and current patch version/language metadata
- **Static Data** (`client.Static`) — Riot static constants (queues, maps, game modes, game types, seasons)

## Example

```go
package main

import (
	"fmt"
	"log"

	"github.com/sirupsen/logrus"

	"github.com/KnutZuidema/golio"
	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/riot/lol"
)

func main() {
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
```

## Maintenance Status

Golio is passively maintained. The `v1.x` line prioritizes backwards compatibility, bug fixes, and additive updates for Riot API changes. Community pull requests and issue reports are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) for local checks and conventions.
