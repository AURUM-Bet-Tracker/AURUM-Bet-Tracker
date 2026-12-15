# Player markets · researched catalogue

Catalogue expanded on 14 December 2026 using official sportsbook rules and market guides.
AURUM is a manual journal; these are entry categories, not an API feed or a
promise that a particular bookmaker offers a market for every fixture.

| Sport | Statistical player categories in AURUM |
| --- | --- |
| Football | Goals, assists, shots, shots on target, passes, tackles, fouls committed/won, anytime/first/last scorer, score or assist, player card, sending off |
| Basketball (including legacy NBA entries) | Points, rebounds, assists, PTS+REB+AST (points + rebounds + assists), assists + rebounds, three-pointers made, steals, blocks, turnovers |
| Handball | Player goals |
| Ice hockey | Goals, assists, points (goals + assists), shots on goal, goalie saves, power-play points, blocked shots |
| Darts | 180s, legs/sets won, highest checkout, 100+ checkouts, bullseyes, three-dart average, nine-dart/170 finish, 180 in every set |
| Tennis | Player aces, player double faults |
| Esports | Player kills, player headshots (applicable FPS titles such as CS2) |

Football and darts include both statistical over/under markets and researched
binary player markets. Other sports retain their existing statistical catalogues. A player's name, the quoted statistic, direction and line must
refer to the same player and period as on the original bet. AURUM does not
apply automatic sport settlement rules: the user records the result.

“Other” does not invent a catalogue for an unspecified sport. For a new player
bet, choose a concrete supported sport. Previously stored entries can be retained
without changing their market. Match and player catalogues are separate for each
accumulator leg. The existing journal format, data location and manual financial
calculations are retained. Historical records are not rejected merely because
their old market/participant combination is no longer offered for new entry.

## Primary sources

- [Stake Sportsbook Rules, Soccer Player Props and Basketball Player Props](https://stake.com/policies/sportsbook): soccer goals, assists, shots, shots on target, passes and tackles; basketball points, rebounds, assists, threes, blocks, steals, turnover statistics, points + rebounds + assists and rebounds + assists.
- [Stake basketball market guide](https://stake.com/sports/basketball): individual over/under points, assists, rebounds and three-pointers.
- [bet365 Handball Rules, Player Match-Ups/Performances and Player Total Goals](https://help.bet365.com/s/en/sportsrules/handball): individual player goal-performance markets.
- [bet365 Ice Hockey Rules, NHL Player Performance Markets](https://help.bet365.com/s/en/sportsrules/ice-hockey): player points, assists, blocked shots, shots on goal, power-play points and goalie saves.
- [Stake ice-hockey market guide](https://stake.com/sports/ice-hockey): individual goals and assists.
- [bet365 Tennis Rules, Aces/Double Faults Markets](https://help.bet365.com/s/en/sportsrules/tennis): aces and double-fault statistical markets.
- [Stake CS2 market guide](https://stake.com/sports/counter-strike): individual total kills and total headshots. Esports statistics depend on the title; headshots are not a League of Legends statistic.

## Deutsch

Die Auswahl enthält recherchierte Spielerstatistiken und bei Fußball sowie Darts auch Ja/Nein-Spielermärkte.
Bei Spielerwetten erscheinen keine Spielmärkte wie 1x2, Handicap oder Gesamtwerte
beider Teams. Über/Unter und Linie bilden den konkreten Tipp. Die recherchierten
Marktkategorien bedeuten nicht, dass sie bei jedem Anbieter oder jeder Partie
verfügbar sind. Für „Sonstiges“ muss zuerst eine konkrete unterstützte Sportart
gewählt werden. Bestehende Journale bleiben lesbar und vorhandene alte Märkte
können unverändert gespeichert werden. Es werden keine Quoten oder Ergebnisse
abgerufen; Wetten werden weiterhin manuell dokumentiert.


## Beta 9: football team goal totals

Match bets now offer **Tore Heimmannschaft** (Home team goals) and **Tore Auswärtsmannschaft** (Away team goals), alongside whole-match total goals. Choose Over/Under and the line, e.g. home-team Over 0.5. This is separate from individual-player goal props. Both selections are supported in singles, accumulator legs, edits, saved journals, CSV and shared cards. AURUM remains a manual journal and does not infer a game's period or settlement rules.

Pending tickets show prospective **net** profit in the overview, with a Potential/Möglich label and the active accent colour. It is the existing rounded net-profit calculation for a hypothetical win using the ticket's current total odds, including manual odds and voided-leg handling. It excludes the original stake. Realised journal totals, daily results, calendar, profit curve and CSV profit remain unchanged until the user settles a ticket.


## Beta 9: expanded football and darts catalogue

The shared source is [`internal/storage/market-catalog.json`](internal/storage/market-catalog.json).
It defines input types, fixed choices and groups used by both the browser and the
native validator. Labels are translated into German and English. Entries count
categories, not every possible combination of period, line and participant.

| Sport / context | Categories including custom entry | Group examples |
| --- | ---: | --- |
| Football match | 63 | Result, goals, halves, corners, cards and match statistics |
| Football player | 15 | Player totals, goalscorer and cards |
| Darts match | 32 | Match/set/leg winner, handicaps, totals, 180s, checkouts and specials |
| Darts player | 11 | Individual totals, averages and finish specials |

**Inputs:** totals use Over/Under plus a line; handicaps use the participant and
signed line. Both teams to score and other binary markets require Yes/No.
Double chance uses 1X/X2/12; odd/even uses the matching fixed choices.
Exact scores, combined outcomes and other composite selections use explicit text.
Darts participants are labelled Player 1 / Player 2. Each context includes
**Custom market**, where the complete market and pick must be written in the
selection, including the period if relevant. Match and player bets stay distinct.

This is a broad journal catalogue, not a claim to enumerate every bookmaker's
proprietary market. Odds, eligibility, periods and settlement rules remain those
of the original bookmaker. Users manually record results; AURUM does not infer
Asian half wins/losses, place bets, abandoned-game rules or statistical providers.
When needed, the existing net-profit override records the actual financial result.
All new modes work in singles, accumulators, editing, stored journals and share
cards. The journal schema and local data folder are unchanged.

Additional primary market references:

- [bet365 football betting markets](https://help.bet365.com/s/en-bg/sports/football-betting-markets)
- [bet365 soccer rules and specialist market sections](https://help.bet365.com/s/en/sportsrules/soccer)
- [bet365 darts rules](https://help.bet365.com/s/en-gb/sportsrules/darts)
- [Stake sportsbook rules](https://stake.com/policies/sportsbook)
