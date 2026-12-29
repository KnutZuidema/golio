package lol

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"
	"github.com/KnutZuidema/golio/internal/mock"
)

func TestMatchClient_List(t *testing.T) {
	t.Parallel()
	startTime := time.Unix(1700000000, 0)
	endTime := startTime.Add(time.Hour)
	queue := 420
	tests := []struct {
		name    string
		options []*MatchListOptions
		want    []string
		wantQ   string
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response with options",
			options: []*MatchListOptions{{
				Queue:     &queue,
				Type:      "ranked",
				StartTime: startTime,
				EndTime:   endTime,
			}},
			want:  []string{"EUW1_1"},
			wantQ: "count=20&endTime=1700003600&queue=420&start=0&startTime=1700000000&type=ranked",
			doer:  mock.NewJSONMockDoer([]string{"EUW1_1"}, 200),
		},
		{
			name:    "nil option is ignored",
			options: []*MatchListOptions{nil},
			want:    []string{},
			wantQ:   "count=20&start=0",
			doer:    mock.NewJSONMockDoer([]string{}, 200),
		},
		{
			name:    "not found",
			wantQ:   "count=20&start=0",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&MatchClient{c: client}).List("puuid-1", 0, 20, tt.options...)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/match/v5/matches/by-puuid/puuid-1/ids", req.URL.Path)
				assert.Equal(t, tt.wantQ, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestMatchClient_ListStream(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		makeOpts  func() []*MatchListOptions
		wantCount int
		wantQ     string
		wantErr   error
	}{
		{
			name: "paginates with queue option",
			makeOpts: func() []*MatchListOptions {
				queue := 420
				return []*MatchListOptions{{
					Queue: &queue,
					Type:  "ranked",
				}}
			},
			wantCount: 100,
			wantQ:     "count=100&queue=420&start=0&type=ranked",
		},
		{
			name: "nil queue does not panic",
			makeOpts: func() []*MatchListOptions {
				return []*MatchListOptions{{
					Queue: nil,
					Type:  "normal",
				}}
			},
			wantCount: 100,
			wantQ:     "count=100&start=0&type=normal",
		},
		{
			name: "nil option does not panic",
			makeOpts: func() []*MatchListOptions {
				return []*MatchListOptions{nil}
			},
			wantCount: 100,
			wantQ:     "count=100&start=0",
		},
		{
			name: "nil first queue with second option does not panic or bleed",
			makeOpts: func() []*MatchListOptions {
				secondQueue := 450
				return []*MatchListOptions{
					{Queue: nil, Type: "ranked"},
					{Queue: &secondQueue, Type: "aram"},
				}
			},
			wantCount: 100,
			wantQ:     "count=100&start=0&type=ranked",
		},
		{
			name: "nil first option does not shift second option into slot 0",
			makeOpts: func() []*MatchListOptions {
				secondQueue := 450
				return []*MatchListOptions{
					nil,
					{Queue: &secondQueue, Type: "aram"},
				}
			},
			wantCount: 100,
			wantQ:     "count=100&start=0",
		},
		{
			name:      "no options",
			makeOpts:  func() []*MatchListOptions { return nil },
			wantCount: 100,
			wantQ:     "count=100&start=0",
		},
		{
			name: "not found",
			makeOpts: func() []*MatchListOptions {
				queue := 420
				return []*MatchListOptions{{Queue: &queue}}
			},
			wantQ:   "count=100&queue=420&start=0",
			wantErr: api.ErrNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				var doer internal.Doer
				if tt.wantErr != nil {
					doer = mock.NewStatusMockDoer(http.StatusNotFound)
				} else {
					var mu sync.Mutex
					page := 0
					doer = &mock.Doer{
						Custom: func(r *http.Request) (*http.Response, error) {
							mu.Lock()
							curr := page
							page++
							mu.Unlock()
							if curr == 0 {
								return mock.NewJSONMockDoer(make([]string, 100), 200).Do(r)
							}
							return mock.NewJSONMockDoer([]string{}, 200).Do(r)
						},
					}
				}
				recorder := mock.NewRecordingDoer(doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				opts := tt.makeOpts()
				origQueuePtrs := make([]*int, len(opts))
				origQueueVals := make([]int, len(opts))
				origTypes := make([]string, len(opts))
				for i, o := range opts {
					if o == nil {
						continue
					}
					origQueuePtrs[i] = o.Queue
					if o.Queue != nil {
						origQueueVals[i] = *o.Queue
					}
					origTypes[i] = o.Type
				}

				got := (&MatchClient{c: client}).ListStream("puuid-1", opts...)
				for i, o := range opts {
					if o == nil {
						continue
					}
					// Caller option structs and Queue pointers must remain untouched.
					assert.Same(t, origQueuePtrs[i], o.Queue)
					if o.Queue != nil {
						assert.Equal(t, origQueueVals[i], *o.Queue)
					}
					assert.Equal(t, origTypes[i], o.Type)
					// Mutate caller options after ListStream returns to verify isolation under -race.
					o.Type = "mutated"
					if o.Queue != nil {
						*o.Queue = 999
					}
				}

				count := 0
				var gotErr error
				for res := range got {
					if res.Error != nil {
						gotErr = res.Error
						break
					}
					count++
				}
				if tt.wantErr != nil {
					require.Equal(t, tt.wantErr, gotErr)
				} else {
					require.NoError(t, gotErr)
					assert.Equal(t, tt.wantCount, count)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				reqs := recorder.Requests()
				require.NotEmpty(t, reqs)
				assert.Equal(t, http.MethodGet, reqs[0].Method)
				assert.Equal(t, "europe.api.riotgames.com", reqs[0].URL.Host)
				assert.Equal(t, "/lol/match/v5/matches/by-puuid/puuid-1/ids", reqs[0].URL.Path)
				assert.Equal(t, tt.wantQ, reqs[0].URL.RawQuery)
				assert.Equal(t, "API_KEY", reqs[0].Header.Get("X-Riot-Token"))
				if tt.wantErr == nil {
					require.Len(t, reqs, 2)
					assert.Contains(t, reqs[1].URL.RawQuery, "start=100")
					assert.NotContains(t, reqs[1].URL.RawQuery, "mutated")
					assert.NotContains(t, reqs[1].URL.RawQuery, "queue=999")
				}
			},
		)
	}
}

func TestMatchClient_Get(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *Match
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &Match{},
			doer: mock.NewJSONMockDoer(Match{}, 200),
		},
		{
			name: "decodes endOfGameResult from wire JSON",
			want: &Match{
				Metadata: &MatchMetadata{
					DataVersion:  "2",
					MatchID:      "EUW1_1",
					Participants: []string{"puuid-1"},
				},
				Info: &MatchInfo{
					EndOfGameResult: "GameComplete",
					GameID:          1,
					PlatformID:      "EUW1",
					QueueID:         420,
				},
			},
			doer: jsonBodyDoer(`{
				"metadata": {
					"dataVersion": "2",
					"matchId": "EUW1_1",
					"participants": ["puuid-1"]
				},
				"info": {
					"endOfGameResult": "GameComplete",
					"gameId": 1,
					"platformId": "EUW1",
					"queueId": 420
				}
			}`),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&MatchClient{c: client}).Get("EUW1_1")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/match/v5/matches/EUW1_1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestMatchClient_GetTimeline(t *testing.T) {
	t.Parallel()
	killType := MatchEventTypeChampionKill
	v5Frames := []*MatchFrame{{
		Timestamp: 60000,
		ParticipantFrames: map[string]*ParticipantFrame{
			"1": {
				ParticipantID:            1,
				CurrentGold:              500,
				TotalGold:                1200,
				GoldPerSecond:            20,
				Level:                    3,
				XP:                       650,
				MinionsKilled:            18,
				JungleMinionsKilled:      4,
				TimeEnemySpentControlled: 1500,
				Position:                 &MatchPosition{X: 1200, Y: 3400},
				ChampionStats: &ChampionStats{
					AbilityHaste:         10,
					AbilityPower:         25,
					Armor:                38,
					ArmorPen:             5,
					ArmorPenPercent:      10,
					AttackDamage:         72,
					AttackSpeed:          105,
					BonusArmorPenPercent: 15,
					BonusMagicPenPercent: 20,
					CCReduction:          5,
					CooldownReduction:    10,
					Health:               700,
					HealthMax:            800,
					HealthRegen:          15,
					Lifesteal:            5,
					MagicPen:             8,
					MagicPenPercent:      12,
					MagicResist:          34,
					MovementSpeed:        345,
					Omnivamp:             3,
					PhysicalVamp:         2,
					Power:                300,
					PowerMax:             400,
					PowerRegen:           18,
					SpellVamp:            1,
				},
				DamageStats: &DamageStats{
					MagicDamageDone:               1000,
					MagicDamageDoneToChampions:    300,
					MagicDamageTaken:              200,
					PhysicalDamageDone:            2500,
					PhysicalDamageDoneToChampions: 600,
					PhysicalDamageTaken:           400,
					TotalDamageDone:               3600,
					TotalDamageDoneToChampions:    950,
					TotalDamageTaken:              650,
					TrueDamageDone:                100,
					TrueDamageDoneToChampions:     50,
					TrueDamageTaken:               50,
				},
			},
		},
		Events: []*MatchEvent{{
			Type:                    &killType,
			Timestamp:               59500,
			RealTimestamp:           1700000059500,
			ActualStartTime:         1700000000000,
			KillerID:                1,
			KillerTeamID:            100,
			VictimID:                6,
			AssistingParticipantIDs: []int{2},
			Bounty:                  300,
			ShutdownBounty:          150,
			KillStreakLength:        2,
			MultiKillLength:         1,
			KillType:                "KILL_FIRST_BLOOD",
			Level:                   3,
			ItemID:                  1055,
			CreatorID:               1,
			FeatType:                1,
			FeatValue:               3,
			GameID:                  123456789,
			GoldGain:                400,
			Name:                    "Summoner1",
			TransformType:           "SLAYER",
			WinningTeam:             100,
			Position:                &MatchPosition{X: 7000, Y: 7000},
			VictimDamageDealt: []*MatchEventDamage{{
				Basic:          true,
				MagicDamage:    0,
				Name:           "Lux",
				ParticipantID:  6,
				PhysicalDamage: 55,
				SpellName:      "LuxBasicAttack",
				SpellSlot:      -1,
				TrueDamage:     0,
				Type:           "OTHER",
			}},
			VictimDamageReceived: []*MatchEventDamage{{
				Basic:          false,
				MagicDamage:    120,
				Name:           "Ahri",
				ParticipantID:  1,
				PhysicalDamage: 0,
				SpellName:      "AhriQ",
				SpellSlot:      0,
				TrueDamage:     40,
				Type:           "CHAMPION",
			}},
		}},
	}}
	const v5WireJSON = `{
		"metadata": {
			"dataVersion": "2",
			"matchId": "EUW1_1",
			"participants": ["puuid-1", "puuid-2"]
		},
		"info": {
			"endOfGameResult": "GameComplete",
			"frameInterval": 60000,
			"gameId": 123456789,
			"participants": [
				{"participantId": 1, "puuid": "puuid-1"},
				{"participantId": 2, "puuid": "puuid-2"}
			],
			"frames": [{
				"timestamp": 60000,
				"participantFrames": {
					"1": {
						"participantId": 1,
						"currentGold": 500,
						"totalGold": 1200,
						"goldPerSecond": 20,
						"level": 3,
						"xp": 650,
						"minionsKilled": 18,
						"jungleMinionsKilled": 4,
						"timeEnemySpentControlled": 1500,
						"position": {"x": 1200, "y": 3400},
						"championStats": {
							"abilityHaste": 10,
							"abilityPower": 25,
							"armor": 38,
							"armorPen": 5,
							"armorPenPercent": 10,
							"attackDamage": 72,
							"attackSpeed": 105,
							"bonusArmorPenPercent": 15,
							"bonusMagicPenPercent": 20,
							"ccReduction": 5,
							"cooldownReduction": 10,
							"health": 700,
							"healthMax": 800,
							"healthRegen": 15,
							"lifesteal": 5,
							"magicPen": 8,
							"magicPenPercent": 12,
							"magicResist": 34,
							"movementSpeed": 345,
							"omnivamp": 3,
							"physicalVamp": 2,
							"power": 300,
							"powerMax": 400,
							"powerRegen": 18,
							"spellVamp": 1
						},
						"damageStats": {
							"magicDamageDone": 1000,
							"magicDamageDoneToChampions": 300,
							"magicDamageTaken": 200,
							"physicalDamageDone": 2500,
							"physicalDamageDoneToChampions": 600,
							"physicalDamageTaken": 400,
							"totalDamageDone": 3600,
							"totalDamageDoneToChampions": 950,
							"totalDamageTaken": 650,
							"trueDamageDone": 100,
							"trueDamageDoneToChampions": 50,
							"trueDamageTaken": 50
						}
					}
				},
				"events": [{
					"type": "CHAMPION_KILL",
					"timestamp": 59500,
					"realTimestamp": 1700000059500,
					"actualStartTime": 1700000000000,
					"killerId": 1,
					"killerTeamId": 100,
					"victimId": 6,
					"assistingParticipantIds": [2],
					"bounty": 300,
					"shutdownBounty": 150,
					"killStreakLength": 2,
					"multiKillLength": 1,
					"killType": "KILL_FIRST_BLOOD",
					"level": 3,
					"itemId": 1055,
					"creatorId": 1,
					"featType": 1,
					"featValue": 3,
					"gameId": 123456789,
					"goldGain": 400,
					"name": "Summoner1",
					"transformType": "SLAYER",
					"winningTeam": 100,
					"position": {"x": 7000, "y": 7000},
					"victimDamageDealt": [{
						"basic": true,
						"magicDamage": 0,
						"name": "Lux",
						"participantId": 6,
						"physicalDamage": 55,
						"spellName": "LuxBasicAttack",
						"spellSlot": -1,
						"trueDamage": 0,
						"type": "OTHER"
					}],
					"victimDamageReceived": [{
						"basic": false,
						"magicDamage": 120,
						"name": "Ahri",
						"participantId": 1,
						"physicalDamage": 0,
						"spellName": "AhriQ",
						"spellSlot": 0,
						"trueDamage": 40,
						"type": "CHAMPION"
					}]
				}]
			}]
		}
	}`
	legacyFrames := []*MatchFrame{{
		Timestamp: 60000,
		ParticipantFrames: map[string]*ParticipantFrame{
			"1": {
				ParticipantID: 1,
				TotalGold:     500,
				Level:         1,
				Position:      &MatchPosition{X: 100, Y: 200},
			},
		},
	}}
	const legacyWireJSON = `{
		"frameInterval": 60000,
		"frames": [{
			"timestamp": 60000,
			"participantFrames": {
				"1": {
					"participantId": 1,
					"totalGold": 500,
					"level": 1,
					"position": {"x": 100, "y": 200}
				}
			}
		}]
	}`
	tests := []struct {
		name    string
		want    *MatchTimeline
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &MatchTimeline{},
			doer: mock.NewJSONMockDoer(MatchTimeline{}, 200),
		},
		{
			name: "decodes v5 timeline and mirrors deprecated fields",
			want: &MatchTimeline{
				Metadata: &MatchMetadata{
					DataVersion:  "2",
					MatchID:      "EUW1_1",
					Participants: []string{"puuid-1", "puuid-2"},
				},
				Info: &MatchTimelineInfo{
					EndOfGameResult: "GameComplete",
					FrameInterval:   60000,
					GameID:          123456789,
					Participants: []*MatchTimelineParticipant{
						{ParticipantID: 1, PUUID: "puuid-1"},
						{ParticipantID: 2, PUUID: "puuid-2"},
					},
					Frames: v5Frames,
				},
				Frames:   v5Frames,
				Interval: 60000,
			},
			doer: jsonBodyDoer(v5WireJSON),
		},
		{
			name: "decodes legacy v4 top-level timeline",
			want: &MatchTimeline{
				Frames:   legacyFrames,
				Interval: 60000,
			},
			doer: jsonBodyDoer(legacyWireJSON),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&MatchClient{c: client}).GetTimeline("EUW1_1")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/match/v5/matches/EUW1_1/timeline", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestMatchClient_ConcurrentRouting(t *testing.T) {
	t.Parallel()
	recorder := mock.NewRecordingDoer(&mock.Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			if r.URL.Path == "/lol/match/v5/matches/by-puuid/puuid/ids" {
				return mock.NewJSONMockDoer([]string{"EUW1_1"}, http.StatusOK).Do(r)
			}
			return mock.NewJSONMockDoer(Match{}, http.StatusOK).Do(r)
		},
	})
	client := internal.NewClient(api.RegionNorthAmerica, "API_KEY", recorder, logrus.StandardLogger())
	mc := &MatchClient{c: client}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			_, err := mc.Get("NA1_1")
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			_, err := mc.List("puuid", 0, 10)
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			_, err := mc.GetTimeline("NA1_1")
			assert.NoError(t, err)
		}()
	}
	wg.Wait()

	assert.Equal(t, api.RegionNorthAmerica, client.Region)
	reqs := recorder.Requests()
	require.Len(t, reqs, 30)
	for _, req := range reqs {
		assert.Equal(t, "americas.api.riotgames.com", req.URL.Host)
	}
}

func TestMatchTimeline_UnmarshalJSON(t *testing.T) {
	t.Parallel()
	const v5JSON = `{
		"metadata": {"dataVersion": "2", "matchId": "EUW1_1", "participants": ["p1"]},
		"info": {
			"endOfGameResult": "GameComplete",
			"frameInterval": 60000,
			"gameId": 42,
			"frames": [{"timestamp": 60000}]
		}
	}`
	const v4JSON = `{
		"frameInterval": 30000,
		"frames": [{"timestamp": 30000}]
	}`
	v5Timeline := func() MatchTimeline {
		frames := []*MatchFrame{{Timestamp: 60000}}
		return MatchTimeline{
			Metadata: &MatchMetadata{DataVersion: "2", MatchID: "EUW1_1", Participants: []string{"p1"}},
			Info: &MatchTimelineInfo{
				EndOfGameResult: "GameComplete",
				FrameInterval:   60000,
				GameID:          42,
				Frames:          frames,
			},
			Frames:   frames,
			Interval: 60000,
		}
	}
	v4Timeline := func() MatchTimeline {
		return MatchTimeline{
			Frames:   []*MatchFrame{{Timestamp: 30000}},
			Interval: 30000,
		}
	}

	tests := []struct {
		name    string
		initial MatchTimeline
		payload string
		want    MatchTimeline
		wantErr bool
	}{
		{
			name:    "null leaves receiver untouched",
			initial: v5Timeline(),
			payload: `null`,
			want:    v5Timeline(),
		},
		{
			name:    "padded null leaves receiver untouched",
			initial: v5Timeline(),
			payload: "  null\n",
			want:    v5Timeline(),
		},
		{
			name:    "malformed JSON returns error and leaves receiver untouched",
			initial: v5Timeline(),
			payload: `{invalid`,
			want:    v5Timeline(),
			wantErr: true,
		},
		{
			name:    "v5 followed by v4 replaces all fields",
			initial: v5Timeline(),
			payload: v4JSON,
			want:    v4Timeline(),
		},
		{
			name:    "v4 followed by v5 replaces all fields and mirrors Info",
			initial: v4Timeline(),
			payload: v5JSON,
			want:    v5Timeline(),
		},
		{
			name:    "v5 followed by empty object clears all fields",
			initial: v5Timeline(),
			payload: `{}`,
			want:    MatchTimeline{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.initial
			err := json.Unmarshal([]byte(tt.payload), &got)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
