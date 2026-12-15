# Match and player market catalogue

Included in AURUM Beta 12, reviewed 15 December 2026.

AURUM is a manual journal. These are entry categories, not an odds feed or a
claim that every bookmaker offers every category for every competition. The
original slip determines its period, overtime treatment and settlement rules.
Use **Custom market** for a particular map, set, combination or specialist offer
that is not represented precisely by a listed category. Write the full market,
participant, period and selection in **Your selection**. No rules are inferred
and no results are automatically settled.

## Scope

| Sport | Match bets | Player bets |
| --- | --- | --- |
| Football | 1x2, double chance, draw no bet, handicaps, goals, home/away goals, BTTS, halves, corners, cards and match statistics | Goals, assists, shots, passes, tackles, fouls, goalscorer and card specials |
| Basketball / legacy NBA | Two-way winner, regulation 1x2, spread, game/team totals, half/quarter winners and totals, winning margin, overtime | Points, rebounds, assists, PTS+REB+AST, two-stat combinations, threes, steals, blocks, turnovers, made field goals/free throws, double/triple-double, first basket, first-half/first-quarter points/rebounds/assists |
| Handball | 1x2, double chance, draw no bet, handicaps, game/team/half goals, winning margin, race to goals, 7m throws scored | Player goals, first/last goalscorer, match top scorer |
| Ice hockey | Regulation 1x2, winner including OT/shootout, handicap, game/team/period totals, period winners, overtime, shootout winner | Goals, assists, points, shots on goal, saves, power-play points, blocked shots, goalie goals against, goalscorer, goalie win/shutout |
| Tennis | Match winner, game/set handicaps, total games/sets, individual-set winner/games/handicap, exact set score, tie-break | Aces, double faults, games won, to win a set, straight-sets win, win from behind |
| Darts | Match/set/leg winners, handicaps, totals, 180s, checkouts, correct score, finish specials | 180s, legs/sets won, highest checkout, 100+ checkouts, bullseyes, average, finish specials |
| Esports | Match/map/round markets, CS2/FPS round and pistol markets, LoL/Dota map kills/towers/duration, title-specific objectives | CS2/FPS kills and headshots; separately labelled LoL/Dota kills |
| Other | Generic match winner, handicap, goal/point totals, custom entry | Custom entry; no invented sport-specific statistics |

Each sport and each role has a custom-entry option. Esports markets are grouped
by title: headshots are not a LoL/Dota statistic. Over/under categories require a
numeric line; handicap requires the participant and a signed line; binary
categories require Yes/No. Composite markets require an explicit textual pick.
Regulation and overtime variants must match the bookmaker's original ticket.

## Search and compatibility

The market field is an editable combobox in single-bet entry/editing and each
accumulator leg. Typing filters the current sport/role, in German or English,
including aliases such as BTTS, Moneyline, PTS/REB/AST and PRA/PAR. Exact and
prefix matches come first. Arrow keys move the highlight and Enter confirms;
Escape or leaving the field restores the current selection. Typing alone never
changes or saves a bet. The explicit **Use as a custom market** action copies the
query into **Your selection**, ready to complete before saving. Search does not
learn or upload a history of personal market text.

The owned shared source is [`internal/storage/market-catalog.json`](internal/storage/market-catalog.json).
JavaScript and Go use the same modes/choices. Historical winner keys and PAR/PRA
remain valid, including the NBA sport alias. Historical keys hidden from new
entry are retained when editing existing records. No schema, financial rules or
data-folder changes are required. Stat combinations use existing Player Prop
counters; Yes/No specials are excluded from numeric progress tracking. The
separate manual Player Prop form keeps its existing supported counter markets.

## Primary sources

Only category names and input structures were researched; no bookmaker rule
text, odds feed or logos are embedded. The catalogue/search feature adds no
runtime network calls or credentials.

- [Stake sportsbook rules](https://stake.com/policies/sportsbook): soccer/basketball/hockey player statistics; CS2, LoL and Dota markets and title distinctions.
- [bet365 football markets](https://help.bet365.com/s/en-bg/sports/football-betting-markets) and [soccer rules](https://help.bet365.com/s/en/sportsrules/soccer): result, goals, team goals, halves and specialist markets.
- [bet365 basketball rules](https://help.bet365.com/s/en/sportsrules/basketball): game props, player performances, quarter performances, double/triple-double and first basket.
- [bet365 handball rules](https://help.bet365.com/s/en/sportsrules/handball): result/half/game props, player goals and goalscorer, successful team 7m throws.
- [bet365 ice-hockey rules](https://help.bet365.com/s/en-gb/sportsrules/ice-hockey): regulation/OT distinction, periods, player/goalie performance categories.
- [bet365 tennis rules](https://help.bet365.com/s/en/sportsrules/tennis): games/sets/handicap, aces/double faults, straight-set and comeback player markets.
- [bet365 darts rules](https://help.bet365.com/s/en-gb/sportsrules/darts): match/leg/set, 180s and checkout/finish markets.
- [bet365 esports rules](https://help.bet365.com/s/en/sportsrules/esports) and [Stake CS2 guide](https://stake.com/sports/counter-strike): map/round/kill markets, player match-ups and FPS headshots.

## Deutsch

Spiel- und Spielerwetten haben je Sportart getrennte, recherchierte Märkte.
Im Wettmarkt-Feld direkt tippen: Die Liste filtert passende Vorschläge, auch mit
englischen Begriffen und üblichen Abkürzungen. Für Sonderfälle „Als eigenen
Wettmarkt erfassen“ wählen und unter „Dein Tipp“ den vollständigen Markt samt
Zeitraum und Auswahl ergänzen. Es wird nichts automatisch gesetzt oder durch
die Suche gespeichert. Bestehende Wetten, Altbezeichnungen und lokale Daten
bleiben kompatibel. Die Kategorien ersetzen keine Buchmacherregeln und umfassen
nicht jede denkbare Sonderwette.
