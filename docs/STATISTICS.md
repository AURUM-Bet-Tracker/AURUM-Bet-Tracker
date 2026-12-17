# Statistics / Statistiken

The popup and Studio use the same local report and filters, using the bet date. Values describe manually logged, editable data, not independently verified performance.

| Metric | Definition |
| --- | --- |
| Net profit | Sum of net results on won/lost slips. Explicit manual net settlements are included. |
| Net ROI | Net profit / stakes on won/lost slips × 100. Pending and void stakes are excluded. |
| Win rate | Won / (won + lost) × 100. Pending and void are excluded. |
| Average odds | Arithmetic, unweighted mean of settled W/L decimal odds. An accumulator counts once at its overall odds. |
| Average winning odds | Arithmetic mean for won slips. |
| Average stake | Settled stake / settled slips, rounded to the currency’s minor unit. |
| Profit factor | Positive net results / absolute negative net results. Without negative results, a dash is shown. |
| Largest daily drawdown | Largest fall from the peak of cumulative daily net results, starting at zero. Same-date bets are grouped first. This is not bankroll or intraday drawdown. |
| Best/worst slip | Maximum/minimum settled net result. |

No settled stake or eligible odds produces a dash. Win rate should be read alongside odds and sample size. Studio retains the date range, settled count and manually logged status.

**Deutsch:** ROI bezieht sich auf den abgerechneten Einsatz von W/L-Wetten. Offen und Storno bleiben außen vor; eine Kombi zählt einmal. Manuelle Netto-Abrechnungen sind enthalten. Durchschnittsquoten sind arithmetisch, nicht einsatzgewichtet. Tageswerte richten sich nach dem Wettdatum. Der größte Rückgang beschreibt kumulierte Tagesergebnisse, kein Bankroll-Konto. Die Statistik ist unabhängig von den Filtern der Übersicht.

Sources consulted: [Betfair on strike rate and winning odds](https://betting.betfair.com/betfair-announcements/betting-apps/how-well-do-you-know-your-strike-rate-and-average-winning-odds-260314-698.html), [Fetch Odds ROI definitions](https://fetchodds.com/calculators/roi). No quoted worked example is used.

## Sport and date rules in Beta 15

The overview, statistics and Studio use the same sport predicate. A pure accumulator belongs to its legs’ common sport; NBA is normalized to Basketball. A mixed-sport accumulator belongs to **Mixed-sport accumulator / Gemischte Kombi**, so its entire stake and profit are not attributed to several sports. An accumulator still counts once. The existing extra Kombi option in report filters selects all accumulators.

Entry, calendar, curve and reports use the bet date. There is no separate settlement-date field or date-basis preference. Optional date metadata from the private test is retained when reading existing JSON, but does not shift or exclude bets.

Cashouts remain in W/L and ROI with their explicit net amount. Positive cashouts require Won, negative cashouts require Lost; a zero-net cashout retains the chosen Won/Lost result, as in the existing manual-settlement model. These are manually recorded results, not verified sportsbook statements.

American odds are a view/input preference. Arithmetic average prices are still calculated from the canonical decimal prices and then displayed in the chosen format; American prices are not averaged directly.
