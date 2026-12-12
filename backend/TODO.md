# TODO

Alignment of the IBU formulas in `pkg/recipe/hop` (and the README) with the
reference notes *IBU Formulas* and *Fórmulas Simplificadas*, checked against
Ray Daniels, *Designing Great Beers* (chapter 9, "Hop bitterness").

**The book is the source of truth.** Where the notes disagree with the book,
the notes are considered wrong and the book was followed. Each item below
says whether it was **followed from the book**, **accepted** from the notes
(and consistent with the book), **rejected**, or is **still open**.

Book references (chapter 9):

- Equation IBU #1: `IBU = W_oz × U × A × 7489 / (V_gal × C_gravity)`.
- `V_gal`: "the larger of the final volume of the boil kettle or the total
  volume of wort in the fermenter".
- `C_gravity = 1 + (G_boil − 1.050) / 0.2`, where `G_boil` is the specific
  gravity of the wort **in the boil kettle**. It applies to every beer with an
  OG above 1.050 and to concentrated boils diluted in the fermenter; it is
  1.0 at or below 1.050 and "can never be less than 1.0".
- Worked example: OG 1.040, boiled as 3 gal and diluted to 5 gal, gives a
  kettle gravity of 1.066 ("5 gallons at 40 GU divided by 3"), C = 1.08 and
  36.4 IBU for 1.5 oz of 6.5% alpha acid hops at 45 minutes.
- Table 9.3, basic hop utilization values (whole / pellet).
- Hop concentration factor (Garetz):
  `HCF = (final vol. ÷ boil vol.) × desired IBU / 260 + 1` (table 9.5).

## Reference example

1 oz of hops, 5% alpha acids (0.05), 60 min boil, full boil ending at 5 US gal.
The notes also give a pre-boil volume of 6 US gal; per the book it plays no
part in the formulas.

| Case     | Formula          | Notes | Book  | Library (now) | Verdict on the notes |
|----------|------------------|-------|-------|---------------|----------------------|
| OG 1.050 | Tinseth          | 17.3  | —     | 17.3          | ok (book has no Tinseth) |
| OG 1.050 | Rager            | 23.0  | —     | 23.0          | ok (book has no Rager) |
| OG 1.050 | Daniels (whole)  | 18.0  | 18.0  | 18.0          | ok |
| OG 1.050 | Daniels (pellet) | 22.5  | 22.5  | 22.5          | ok — library fixed |
| OG 1.080 | Tinseth          | 13.2  | —     | 13.2          | ok (book has no Tinseth) |
| OG 1.080 | Rager            | 21.2  | —     | 20.0          | differs — see below |
| OG 1.080 | Daniels (whole)  | ≈16.6 | 15.6  | 15.6          | **wrong** — notes use GB 1.0667 |

With a full boil the kettle gravity is the OG, so OG 1.080 gives
C_gravity 1.15, not 1.083. These values are covered by
`TestHops_ExpectedBitterness_FullBoil`.

The book has no Rager formula, so its "Book" column is empty. The library's
Rager value (20.0) applies the book's boil gravity rule to Rager's gravity
adjustment, by analogy with Daniels. **Confirmed by Rager's own article**
(Jackie Rager, "Calculating Hop Bitterness in Beer", *Zymurgy* Special 1990,
pp. 53–54, read in a reproduction, see item 13): "if my brew kettle will only
boil 2.5 gallons (half the batch) then my gravity of boil (GB) would be 1.096,
twice the 1.048 OG". GB is the OG scaled by the boiled volume, as in the
book; there is no pre-boil volume. The IBU formula uses the batch volume
(5 gal) with the constant 7462. Rager's original utilization is a table
(e.g. 30.0% at 51–60 min, 5.0% below 5 min); the library keeps the tanh fit
(item 9). Hall's survey (item 9) quotes the same correction with `SG_boil`.

What already matched and was confirmed by the book: Daniels' constant 7489,
the whole-hop table (`[min, max)` ranges), the gravity adjustment
`max(0, (GB − 1.050) / 0.2)`, and the metric constant 1000 (equation IBU #2).
Rager's utilization and constant 7462 and Tinseth's factors are not in the
book and were kept as they were. Tinseth's factors are confirmed by Palmer
(item 10); Rager's tanh fit and constant were kept on purpose and documented
(item 9). Unit conversions use avoirdupois ounces and US gallons, the units of
the book.

## 1. Gravity boiling must use the pre-boil volume — **rejected**

The notes define `GB = (OG − 1) × V_b / V_f + 1` with `V_f` the **pre-boil**
volume, so that `GB < OG` for a full boil.

The book defines `G_boil` as the gravity of the wort in the kettle, applies
the correction to every beer with an OG above 1.050 (OG 1.090 → C = 1.2), and
scales the OG only for concentrated boils diluted in the fermenter, using the
boiled volume (3 gal → 5 gal), never a pre-boil volume.

What was done instead (following the book):

- [x] `wortGravity` stays the gravity at the end of the boil, before any water
      is added: that is the kettle gravity, used as is by the gravity
      adjustment. `calculateGravityBoiling` (which rescaled it) was removed.
- [x] Doc comments in `hop.go` and `bitterness.go` cite the book's definition.
- [x] Tests with the reference example at OG 1.050 (GA = 0) and OG 1.080
      (GA 0.15, Rager 20.0, Daniels 15.6), not GA 0.083 / Rager 21.2.
- [x] The test fixture that reproduces the book's worked example
      (`TestHops_ExpectedBitterness`) now passes the kettle gravity
      (1.040 × 5/3 → 1.0667) instead of the diluted OG. Daniels with pellets
      gives 36.4 IBU, as in the book; whole hops 29.7; Rager 36.1;
      Tinseth 26.6.
- [x] **Decided: no pre-boil volume input.** The pre-boil volume plays no
      part in any formula.

## 2. Gravity diluted twice when water is added after the boil — **accepted**

The diagnosis matches the book: the old code multiplied the end-of-boil
gravity by `batchSize / wortVolume`, pushing GB above the kettle gravity.

- [x] Fixed by using the end-of-boil (kettle) gravity directly, as in the book
      — not by item 1 of the notes.
- [x] Regression test for a top-up batch (`TestHops_ExpectedBitterness_TopUp`:
      3 → 5 gal at 1.0833; Rager 39.4, Daniels 30.8 whole / 38.5 pellet,
      Tinseth 25.6).

## 3. Daniels: pellet utilization column — **accepted, confirmed by the book**

The notes' table is identical to the book's table 9.3.

- [x] Pellet table, picked by `addition.Form` (`danielsUtilizationTable`).
      The code comment cites table 9.3 and no longer says it is unverified.
- [x] Test: reference example with pellets at OG 1.050 → 22.5 IBU.
- [x] Pellet column in the README.

## 4. README

- [x] **Gravity boiling — rejected as written in the notes.** The README does
      not describe *sg* as the OG of the final batch with a pre-boil *V_f*; it
      follows the book: *sg* is the gravity in the kettle at the end of the
      boil, equal to the OG for a full boil, with the book's worked example.
- [x] **Tinseth with the average boil gravity — not covered by the book.
      Decided: keep the end-of-boil gravity**, consistent with the other
      methods and with Tinseth's own calculators (below). The README's
      formula reference explains the three conventions, the numbers, and
      how to pass the start or average boil gravity instead.
      Palmer (item 10) uses the gravity of the boil, not the OG, and takes
      the **initial** boil gravity; he notes that "others have suggested
      that the average boil gravity should be used" and puts the difference
      at 1–3 IBU. The end-of-boil gravity is higher than both, so the
      library's Tinseth sits slightly below Palmer's. Decide whether to keep
      it (consistent with Rager and Daniels) or say so in the README.
      **Online sources (item 13) favour the average boil gravity:** Tinseth
      himself, second hand (a 1995 Valhalla Brewing newsletter reporting his
      reply, and Alchemy Overlord's "Specific Gravity and IBUs", which says
      Tinseth "uses the term 'average gravity' to denote the average specific
      gravity of the wort during the boil"), the Foambyte IBU calculator
      ("Average gravity of the wort during the boil") and others. Palmer
      alone uses the initial gravity; no source uses the end-of-boil gravity.
      For the reference example the three give 18.6 / 17.9 / 17.3 IBU at
      OG 1.050 and 14.9 / 14.0 / 13.2 at OG 1.080 (initial / average / end,
      pre-boil 6 gal). Tinseth's own page (realbeer.com/hops) is offline and
      the archived copy could not be fetched. **But Tinseth's own tools
      disagree with his text** (Homebrew Digest #2695, 23 April 1998,
      "Tinseth's IBU calculation" and "Tinseth 'Boil Gravity'"): Fred Johnson
      writes that "on his web page he refers to using the AVERAGE gravity",
      yet Tinseth's BrewCalc 1.1 spreadsheet "uses the POST-BOIL gravity" and
      the formula "appears to be derived from post-boil gravity data"; Troy
      Hager finds that "the calculators on Tinseth's website agree with the
      program's results _if_ the gravity you use is the original gravity,
      i.e. post-boil gravity". So the text says average, the tools and
      possibly the fit say post-boil, which is what the library uses. An
      optional pre-boil gravity for Tinseth alone was considered and not
      added. The reference notes said "ideally the average boil gravity"
      but their code passed the fermenter OG, which for a concentrated boil
      topped up (3 → 5 gal, OG 1.050) gives 17.3 IBU against the library's
      12.8; the notes were corrected to the kettle gravity.
- [x] Daniels: pellet column in the utilization table, citing table 9.3.
- [x] **Tinseth +10% for pellets — rejected.** Online (item 13) the 10%
      traces back to a ProMash default, applied by Brewer's Friend; a forum
      report (second hand) says Tinseth "never once tested a pellet hop".
      The book has no Tinseth
      formula and only says the whole/pellet difference "may range from
      25 percent to undetectable"; no source by Tinseth was found. The README
      says Tinseth ignores the hop form. Hall (item 9) confirms it: "The
      Tinseth method does not include any correction factors except the boil
      gravity correction factor." Palmer (item 10) only says pellets give a
      "small increase in isomerization due to shredding", with no number.
- [x] The README now says the formulas follow the book wherever it covers
      them, and no longer mentions the removed HTTP API.

## 5. Garetz — partly from the book

- [x] **Followed from the book:** the hop concentration factor uses
      `(final vol. ÷ boil vol.) × IBU / 260 + 1`. The "desired IBU" is solved
      by fixed-point iteration instead of the hard-coded 25.
- [x] Elevation is an input (`ElevationInMeters`, 0 = sea level) instead of
      the hard-coded 2500 ft. The book only says altitude matters above about
      3,000 ft; the temperature factor comes from Garetz's own book, which was
      not checked. Hall (item 9) quotes it as `1 / (1 + E_ft / 27500)`, the
      same factor. Also confirmed by Brew Your Own, "High Elevation Brewing"
      (`TF = ((elevation in feet / 550) × 0.02) + 1`, a multiplier on the
      bittering hops, i.e. dividing utilization; Denver 5,280 ft → 1.19), by
      Norm Pyle's Hops FAQ (TF in the combined adjustment `GF × HF × TF`) and
      by Asian Beer Network, which cites *Using Hops* p. 137. Several
      secondary sources agree; the book itself is still unchecked.
- [x] **Rejected:** computing the boil gravity from a pre-boil volume and the
      final OG (same reason as item 1). The boil gravity is the end-of-boil
      gravity.
- [x] Gravity factor clamped at 1 at or below 1.050, applying the book's rule
      for C_gravity ("can never be less than 1.0"). The book does not cover
      Garetz's own gravity factor; Hall (item 9) shows it is Rager's, which
      settles it.
- [x] Utilization clamped at 0 for very short boils.
- [x] Final volume: Garetz now uses the larger of the end-of-boil and
      fermenter volumes (`finalVolume`, item 6), for V_gal and for the
      concentration factor, so the factor is never below 1. Before, it used
      the fermenter volume, and wort lost after the boil gave a factor
      below 1. The tests use a concentrated boil topped up (5 → 6.5 gal),
      and a new case covers wort lost after the boil (6.5 → 5 gal).
- [x] `GaretzMethod` added. `Hops.ExpectedBitterness` takes a
      `BitternessRequest`, whose `ElevationInMeters` only Garetz uses. The
      hopping rate factor is solved from the total IBU (item 7) and divides
      every addition, so the per-addition values add up to the total.
      Tests: `TestHops_ExpectedBitterness_Garetz`.

## 6. Final volume V — **followed from the book** (not in the notes)

- [x] `Hops.ExpectedBitterness` takes the end-of-boil volume again and the
      formulas use the larger of it and the batch size (`finalVolume`), as
      the book defines `V_gal`. Water added after the boil dilutes the
      bitterness; wort lost after the boil does not concentrate it. Applied to
      Daniels (book) and, by the same reasoning, to Rager, Tinseth and
      Garetz.
- [x] Test: `TestHops_ExpectedBitterness_UsesLargerFinalVolume`.

## 7. Daniels' hop concentration factor — **followed from the book, as an option**

The book recommends multiplying the denominator of equation IBU #1 by the hop
concentration factor for every boil addition when part of the wort is boiled
or the target is above 50 IBU. It presents it as an optional refinement.

- [x] **Option, off by default.** `BitternessRequest.HopConcentration`
      applies `HCF = (final vol. ÷ boil vol.) × IBU / 260 + 1` (table 9.5) to
      the denominator of every boil addition of `DanielsMethod`. Without it
      the results are unchanged. Other methods ignore it.
- [x] **The total IBU feeds the factor**, as the book's "desired IBU" (table
      9.5) is the IBU of the beer, not of one addition. It is solved by the
      same fixed-point iteration as Garetz (`hoppingRateFactor`, shared), and
      the same factor divides every addition.
- [x] **Rejected alternative: Hall's per-addition factor.** Hall (item 9)
      feeds each addition's own IBU into the factor (60 min: 34.05 IBU →
      0.8842; 20 min: 9.29 → 0.9655) and gets 46.51 IBU for his sample beer
      (45.5 measured). Following the book, the library uses the total: on
      the same beer Daniels with the factor gives 32.94 / 8.24 / 2.75
      (**43.92**, HCF 1.1689), against 38.51 / 9.63 / 3.21 (51.34) without
      it. Tests: `TestHops_ExpectedBitterness_HallSampleBeer`.

## 8. Color — **followed from the book** (not in the notes)

Book references (chapter 7, "Color"): `SRM × 1.97 = EBC` and
`EBC ÷ 1.97 = SRM`; `MCU = Lovibond rating × lb ÷ gal` in the fermenter;
table 7.8 lists malt colors as "SRM (or Lovibond)".

- [x] SRM ↔ EBC uses a single factor, 1.97, both ways (`ebcPerSRM`), as in
      the book. The old 0.508 factor made round trips drift.
- [x] Malt ratings: the MCU uses the malt rating as given in SRM or °L — the
      same scale for malts per the book — and EBC ÷ 1.97
      (`color.Color.MaltRating`). Before, a rating in SRM was converted with
      the beer-color formula `(SRM + 0.76) ÷ 1.3546`, which lowered the MCU
      (3 SRM became 2.78 °L). Test: the book's MCU example (8 lb at 2.5 °L
      and 2 lb at 40 °L in 5 gal → MCU 20).
- [x] **MCU → SRM: kept Morey** (`SRM = 1.4922 × MCU^0.6859`), which is not
      from the book. Checked against the book's figure 7.8 and table 7.10.

### MCU → SRM in the book

Figure 7.8 plots measured beers and two regression lines. The book does not
print their equations; the coefficients below were read off the chart
(approximate, about ±0.2 SRM):

| Line   | Data                                   | Equation (read off the chart) |
|--------|----------------------------------------|-------------------------------|
| Solid  | Commercial beers (published data)      | SRM ≈ 0.2 × MCU + 8.4         |
| Dashed | Homebrewed beers (Daniels' own data)   | SRM ≈ 0.3 × MCU + 4.7         |

The book warns that both lines show "considerable variation" and recommends
table 7.10, an approximate correlation built from the lines and Daniels'
studies. For MCU 1–10 it notes that MCU and SRM can be very close ("4 MCUs
can give almost 4 °SRM") and that the process drives most of the color.

| MCU | Morey (library) | Solid line | Dashed line | Table 7.10 |
|-----|-----------------|------------|-------------|------------|
| 4   | 3.9             | 9.2        | 5.9         | 1–10 ("almost 4") |
| 20  | 11.6            | 12.4       | 10.7        | 8–12       |
| 40  | 18.7            | 16.4       | 16.7        | 14–17      |

Why Morey stays: it is the only curve consistent with the book's remark on
the low range, where neither line applies, and it falls inside table 7.10 up
to about MCU 25 (MCU 30 gives 15.4 SRM, just above the 11–15 row). Above
that it runs slightly darker than the table.

- [x] Documented in the README that the MCU → SRM estimate is
      approximate and cite table 7.10 as the book's guidance.

Morey is also the de facto standard (item 13): BeerSmith ("an excellent
estimate of beer color throughout the range from 1-50 SRM"), Brewfather and
Grainfather (both `1.49 × MCU^0.69`) and *Craft Beer & Brewing* use it. That
shows it is common, not that it is accurate.

## 9. Hall's survey (Zymurgy 1997) — **secondary source**

Michael L. Hall, "What's Your IBU", *Zymurgy* Special 1997, pp. 54–67.
It compares the Rager, Garetz, Mosher,
Tinseth, Noonan and Daniels methods. It is a secondary source: the book still
wins where they differ, and Hall says he "corrected obvious errors" in some
methods. It cites Daniels' 1996 edition.

What it confirms:

- One basic equation for every method, `IBU = 0.7489 × W_oz × A% × U% /
  V_gal`, with V_gal the final volume of the beer.
- Daniels' whole-hop table (Hall's table 1) matches `danielsWholeUtilizationTable`.
- Boil gravity factor `F_bg = 1 / (1 + 5 (SG_boil − 1.050))`, 1 at or below
  1.050, used by Rager, Papazian, **Garetz** and Daniels. This settles item 5:
  Garetz's gravity factor is Rager's, so the library's GF is right.
- Garetz's elevation factor `F_bp = 1 / (1 + E_ft / 27500)`, the same as the
  library's `TF = 1 + E_ft / 550 × 0.02` in the denominator.
- Garetz's hopping rate factor `1 / (1 + (V_final / V_wort)(IBU / 260))`,
  as in the book.

What it adds (not applied):

- [x] **Rager's utilization is a table, not a curve — fit kept.** Rager's
      1990 article gives stair-step values (e.g. 30.0% from 52.5 min); the
      library uses the later tanh fit `18.11 + 13.86 tanh((t − 31.32) /
      18.27)`, which gives 30.8% at 60 min, with the constant 7462 that
      comes with it (Hall uses 7489). Kept on purpose, so the curve has no
      jumps between minutes; documented in `rager.go` and the README.
- [x] **Garetz's utilization is a table too — fit kept** (0% below 12.5
      min, 20% at 52.5–60 min, 23% at 90 min); the library's tanh fit gives
      21.1% at 60 min. Same reason; documented in `garetz.go` and the README.
- [x] **Closed form for the hopping rate factor — not applied.**
      `IBU = 130 V_wort / V_gal × [−1 + √(1 + 0.0115215 W_oz A% U%* / V_wort)]`,
      with `U%* = U% / F_hr`, holds for one addition, i.e. for Hall's
      per-addition factor. The library keeps the book's total-IBU factor
      (item 7) and its fixed-point iteration, which converges to the root
      of the same quadratic for the total.
- [x] **Decided: not implemented.** Garetz's other factors, not applied by
      `GaretzMethod` (item 5), which keeps gravity, hopping rate and
      elevation only: hop form
      1.1 for pellets boiled 10–30 min; storage `e^(−k M_t M_st t)`; hop bag
      0.9 / 0.8; yeast flocculation 0.95 / 1.0 / 1.05; filtration 1.0–0.975.
      Few tools apply them (item 13): Alchemy Overlord's Garetz calculator
      applies hop form, yeast, filtration and freshness, and dropped the bag
      factor because "previous experiments have shown this has no effect";
      BeerSmith applies none. If any is added, hop form is the candidate;
      the bag factor can be rejected.
- [x] Hall says Daniels' 1996 edition gives no pellet factor, only "between
      1 and 1.25". The edition used here is
      "© 1996, 2000", ISBN 978-0-937381-50-2: the 2000 revision, which has the
      pellet column (table 9.3). The README already cites "1996, 2000" and
      that ISBN.
- [x] **Measured reference case**, now a test
      (`TestHops_ExpectedBitterness_HallSampleBeer`, plugs as whole hops,
      the dry hop ignored): 11.5 gal full boil, boil gravity 1.057, East Kent Goldings plugs at 5.1% (5 oz at 60 min, 2 oz
      at 20, 2 oz at 5, plus dry hops), measured at 45.5 IBU by Siebel. Hall's
      values without the hopping rate factor: Tinseth 35.97 / 8.71 / 2.86
      (47.54 total; the library gives 35.97 / 8.71 / 2.87, 47.55); Daniels
      with the factor 34.05 / 9.29 / 3.17 (46.51). The library's Daniels
      without the factor gives 38.51 / 9.63 / 3.21 (51.34); applying Hall's
      per-addition factors to those reproduces 34.05 / 9.30 / 3.17. With the
      library's total-IBU factor (item 7) it gives 32.94 / 8.24 / 2.75
      (43.92).

## 10. Palmer, *How to Brew* — **secondary source**

John Palmer, *How to Brew*, section 5.5 "Hop Bittering Calculations".
It covers Tinseth only, citing Tinseth's
*The Hop Page* (1995) and personal communication with him.

What it confirms:

- Tinseth's factors, as in the library:
  `Utilization = f(G) × f(T)`, `f(G) = 1.65 × 0.000125^(Gb − 1)`,
  `f(T) = [1 − e^(−0.04 × T)] / 4.15`. (The prose says "0.00125", a typo:
  the formula above it has 0.000125.)
- `IBU = AAU × U × 75 / V_recipe`, with 74.89 for ounces and gallons and 10
  for grams and liters with % alpha acids: the same constant as Daniels.
- Gb is the gravity **of the boil**, not the OG: for a concentrated boil it
  is the kettle gravity, and V is the recipe (final) volume, as in items 1
  and 6. Palmer takes the gravity at the **start** of the boil and his
  example ignores evaporation, so its 1.080 is passed to the library as the
  end-of-boil gravity unchanged (item 4).
- Worked example: 6 lb DME boiled in 3 gal, topped up to 5 gal (boil
  gravity 1.080); 1.5 oz Perle 6.4% at 60 min and 1 oz Liberty 4.6% at
  15 min give 25 + 6 = **31 IBU**. The library gives 31.35 (whole hops,
  wortGravity 1.080, wortVolume 3 gal, batchSize 5 gal).

What it does not settle: Rager, Garetz, the pellet factor and MCU → SRM.

- [x] Palmer's worked example is a Tinseth reference test
      (`TestHops_ExpectedBitterness_PalmerExample`: 31.35, about 25 + 6).

## 11. Efficiency and post-boil volume — **decided**

Code review items 4, 5, 10 and 12 (ROADMAP.md) for `pkg/recipe/fermentable`.
The book does not define the efficiency the library uses, so this is a
decision, not a citation. Efficiency is the brewhouse efficiency **into the
boil kettle**. The kettle gravity at the end of the boil is points ÷
post-boil volume; the OG equals it, diluted only by water added after the
boil: points ÷ max(post-boil volume, batch size), the same rule as Daniels'
`V_gal` (item 6). Wort lost after the boil does not concentrate it.

- [x] `ExpectedGravity(GravityRequest) Gravity` returns the end-of-boil,
      original and final gravities; a zero `PostBoilVolume` means the batch
      size. Test: 266 points at 5.5 gal → 1.048 in the kettle and in a 5 gal
      fermenter (the old code gave 1.053); top-up 3 → 5 gal.
- [x] `Fermentable.LateAddition`: left out of the pre-boil gravity.
- [x] `Contributions` (points, weight and points shares, GU per volume).
- [x] `Efficiency` and `PreBoilEfficiency`, the inverses; NaN when nothing is
      mashed.
- [x] Zero volumes give ±Inf or NaN, documented (code review item 6).

## 12. Bottle priming — not in the book

Daniels, *Designing Great Beers*, does not cover bottle priming, so
`pkg/recipe/carbonation` rests on the following sources and assumptions
instead of the book.

- **Residual CO₂:** `3.0378 − 0.050062·T + 0.00026555·T²` volumes, with T in
  °F, the highest temperature the beer reached after fermentation started.
  This is the quadratic fit widely published in homebrew priming calculators.
  At least three of them (Captain Brew, Homebrew Academy, Niche Calculators)
  attribute it to Michael L. Hall, "Brew by the Numbers — Add Up What's in
  Your Beer", *Zymurgy* vol. 18 no. 2, Summer 1995 (the same author as
  item 9), with the priming formula
  `PS (g) = 15.195 × V_gal × (CD − 3.0378 + 0.050062 T − 0.00026555 T²)`.
  The article itself was not read, so the citation is secondary.
- **Sugar factors:** derived from fermentation stoichiometry with standard
  atomic weights, not taken from published tables. Sucrose
  (C12H22O11 + H2O → 4 C2H5OH + 4 CO2, 342.297 g/mol) gives 3.844 g/L per
  volume of CO₂; dextrose monohydrate (C6H12O6·H2O, 198.17 g/mol, 2 CO2)
  gives 4.451 g/L per volume. Both assume complete fermentation of the sugar.
  Brew Your Own, "Dose Carbing", gives the same yields (198 g of glucose
  monohydrate → 88 g of CO₂, 0.444; sucrose 4 CO₂, 0.514) with 1 volume =
  1.97 g/L.
- **1 volume of CO₂ = 1.977 g/L:** the density of CO₂ at 0 °C and 1 atm
  (about 1.9768 g/L), the usual brewing definition of a volume of CO₂.
- **Sanity check:** 5 US gal at 2.4 volumes and 68 °F needs about 130 g
  (4.6 oz) of corn sugar or 112 g (3.9 oz) of table sugar, in line with
  common calculators.
- **Clamp:** when the residual CO₂ meets or exceeds the target the result is
  zero rather than negative.
- **Not modelled:** sugar in other forms (honey, DME, dextrose anhydrous),
  and the volume added by the priming solution. Calculators disagree on DME
  (Omni 0.68 relative to sucrose; Brewer's Friend 68% attenuation; Brew Your
  Own 75% fermentable × 0.51) and on honey (Omni 0.78; Homebrew Academy
  38 PPG × 95%). If DME is added, take its fermentability as an input rather
  than a fixed constant; honey has no consensus. Palmer (*How to Brew*,
  chapter 11, table 13, "Priming Sugars for 5 US Gallons") gives corn sugar
  114 g, cane sugar 104 g, honey 133 g and DME 152 g for the same level
  (about 2.5 volumes with 4 oz of corn sugar), i.e. relative to corn sugar:
  cane 0.91, honey 1.17, DME 1.33. Palmer's cane/corn ratio (0.91) is
  higher than the library's stoichiometric one (3.844 / 4.451 = 0.86). He
  uses a nomograph for temperature and cites no formula.

## 13. Online sources (December 2026) — **secondary, by count of agreement**

Searched to settle the open items. Confidence means "more independent sources
say A than B", not that A is proven. The book still wins where it applies.

| Question | Majority | Minority | Confidence |
|----------|----------|----------|------------|
| Rager's boil gravity (top of file) | OG × batch / boiled volume, no pre-boil volume (Rager's article, Hall) | — | High (primary) |
| Tinseth's gravity (item 4) | Average boil gravity (Tinseth's text, second hand; Alchemy Overlord, Foambyte, 4calculators, HomebrewTalk) | Post-boil (Tinseth's own BrewCalc and web calculators, per Homebrew Digest #2695); initial (Palmer) | Medium: text and tools disagree |
| Tinseth +10% for pellets (item 4) | Not from Tinseth (ProMash default) | — | Medium-high |
| Garetz TF (item 5) | `1 + E_ft / 550 × 0.02`, dividing utilization (Brew Your Own, Hall, Norm Pyle, Asian Beer Network) | — | High |
| Garetz extra factors (item 9) | Rarely applied (BeerSmith none) | Alchemy Overlord applies four, drops the bag | Medium |
| MCU → SRM (item 8) | Morey (BeerSmith, Brewfather, Grainfather, *Craft Beer & Brewing*) | — | High (as a convention) |
| Residual CO₂ (item 12) | Hall, "Brew by the Numbers", *Zymurgy* 1995 | One site gives another formula for Hall | Medium-high |
| Sugar CO₂ yields (item 12) | Stoichiometry (Brew Your Own) | — | High |

Not reached (tried twice): Tinseth's own page and Norm Pyle's Hops FAQ
(realbeer.com retired; Wayback Machine snapshots of 23 Dec 2005 and 3 Jan
2006 exist but every download timed out), the Valhalla Brewing newsletter
(domain gone, no Wayback snapshot), Garetz's *Using Hops* and Hall's "Brew by
the Numbers" (not online), Grainfather's IBU help page (removed), and the
Brewer's Friend and HomebrewTalk threads (403). Palmer's priming chapter was
reached on the second try (`howtobrew.com/section-1/chapter-11`).

## 14. Fermentation projection — **decided** (not in the book)

The book has no model of gravity over time. Screen 04 draws the readings and
a dashed projection down to the expected FG.

- **Model:** first-order decay of the gravity above the FG,
  `G(t) = FG + (G₀ − FG) e^(−kt)`. On the wireframe's readings (OG 1.051,
  US-05 at 77 %, FG 1.0117) `ln((G − FG) / (OG − FG))` falls almost linearly
  (−0.57, −1.25, −2.00, −2.48, −2.84 over D1–D5), so the model fits.
- **Asymptote:** the expected FG is an input, not fitted. A three-parameter
  fit (free FG) needs readings near the end to be stable, which is exactly
  when a projection is least useful.
- **Fit:** weighted least squares on `ln(G − FG)` with weights `(G − FG)²`.
  Unweighted and `(G − FG)` weights were compared on the wireframe's readings:
  k = 0.61, 0.66, 0.69 per day, FG + 1 point at D5.8, D5.6, D5.3. The
  squared weights reproduce the early readings best and stay within 0.0008
  of the late ones.
- **G₀ fitted, not the OG:** a lag phase after pitching would otherwise bend
  the rate.
- **Not modelled:** temperature (diacetyl rest, cold crash), the yeast
  growth (sigmoid) phase, and readings below the expected FG (left out of
  the fit; the beer is out-attenuating the estimate).

## 15. Unit systems — **decided**

The wireframes have a metric / imperial toggle. `system.System` maps each
quantity to a display unit; the library has no user preference storage
(section 2 of the roadmap).

- **Two systems, metric and US:** no separate imperial system. The book and
  every formula use US gallons and avoirdupois ounces; imperial volumes are
  still in `volume` for a caller that needs them.
- **Quantities in the system:** volume and small volume, mass and small mass
  (grains in kg / lb, hops in g / oz), temperature, pressure (bar / PSI) and
  elevation (m / ft, new `length` package).
- **Left out:** color (SRM / EBC) and density (SG / Brix) follow the malt
  data or the instrument, not the unit system.
- **Formulas unchanged:** they keep taking measurement types, and elevation
  stays a `float64` in meters; `To(unit)` on each type converts for display.

## 16. Style catalog: BJCP 2021 — **decided**

The style seed followed the BJCP 2015 guidelines, through a JSON export and a
one-off script. It now follows the *BJCP 2021 Style Guidelines* (English
edition); the changes, and what was applied to the data, are in
[seed/TODO.md](seed/TODO.md).

- **English text:** descriptions stay in English, as in the 2015 seed. The
  current edition of the guidelines includes their errata (15B Irish Stout
  ABV, X2 IPA Argenta ABV, X3 Italian Grape Ale OG and FG).
- **Local styles included:** the five styles of Appendix B (X1-X5) are in the
  catalog, with no category and the category the guidelines suggest for
  entering them.
- **Versioned generator:** `cmd/stylegen` reads the text of the guidelines
  and `seed/style_overrides.csv` (slug, country and glass, which the
  guidelines do not give) and writes `seed/style_insert.sql`, including the
  categories and tags. Slugs of the 2015 seed are kept, so references to
  them survive; renamed styles get new slugs.
- **Text extraction:** `tools/pdftext.py` (PyMuPDF), run with `uv`. It
  replaced a PDFKit script, which only ran on macOS and split a few lines
  that PyMuPDF keeps whole ("“-ator”" in 09A Doppelbock). The parser
  accepts both layouts: table cells and page numbers on lines of their own,
  repeated spaces.
- **Code:** `style.Style` is unchanged; only its doc comments name the
  2021 edition. No formula depends on the guidelines.

## 17. Batch logbook: brew day — **decided**

What the brew day records (screens 03 and 08) and how it is compared with
the recipe. The logbook stores only what was recorded; every comparison is
derived.

- **Comparisons in the backend:** `batch.NewReport` joins `Recipe.Stats`
  with the log, like `Recipe.Stats` does for the recipe: planned vs. actual
  (pre-boil volume and gravity, post-boil volume, OG, fermenter volume),
  brewhouse efficiency so far, and the points still to record. The app only
  formats: deltas, colors, the timer and the chart. Nothing derived is
  stored.
- **One measurements table:** a measurement has a time, a stage (a brew-day
  step, or fermentation, maturation, conditioning) and any of a volume, a
  temperature, a pH and a gravity, so "28,4 L · 1.041" is one row. A
  *point* (pre-boil, post-boil, original, fermenter, final), at most one
  per batch, makes it the actual value of a planned one. Fermentation
  readings will be measurements of the fermentation stage.
- **Instrument from the unit:** a gravity in Brix is a refractometer
  reading, in SG a hydrometer reading, as in `RefractometerCorrection`. The
  wort correction factor is stored on the batch (`Batch.WortCorrection`):
  it belongs to the refractometer used, not to the recipe.
- **Efficiency so far:** from the end-of-boil gravity (the post-boil point,
  else the OG) and the post-boil volume, with `Recipe.Efficiency`; before
  that, from the pre-boil point with `Recipe.PreBoilEfficiency`.
- **Boil schedule: hops only.** The batch records when each boil hop of
  the recipe went in, by its index in the recipe version it brews. Kettle
  finings, nutrients and other "misc" ingredients are not in the recipe
  yet (ROADMAP).
- **Steps:** the seven brew-day steps store a start and a completion time;
  the status (pending, current, done), the count done and the time elapsed
  are derived.

## 18. Batch logbook: fermentation — **decided**

What screen 04 shows of the readings, derived by `batch.NewReport`
(`FermentationReport`). Nothing new is stored: a reading is a measurement
of the fermentation stage with a gravity (item 17).

- **Readings:** the original-gravity point, then every fermentation
  measurement with a gravity, by time, with their day Dn from the brew day.
- **Corrected SG:** the OG point is unfermented wort (Brix ÷ WCF). A Brix
  reading of fermenting beer goes through Terrill's formula against the raw
  OG measurement, else the recipe's planned OG; an SG reading is used as is.
  On the wireframe's readings (OG 1.051, WCF 1.04) Terrill gives 1.0335,
  1.0226, 1.0163, 1.0141, 1.0135; the screen shows 1.034, 1.023, 1.017,
  1.015, 1.014, illustrative values, not a different formula.
- **So far:** attenuation and ABV from the OG (measured, else planned) to
  the latest reading, against the recipe's planned ones. Nil until a
  fermentation reading exists.
- **Target temperature:** the range of the recipe's yeast, unless an event
  in progress sets one (item 19). No per-batch target is stored.
- **Pitch time:** the completion of the pitching step, else its start,
  else the time of the OG point, else of the first reading. The projection
  counts its time from there.
- **Projection's FG:** from the measured OG with the yeast's expected
  attenuation, else the recipe's FG, so a batch that missed its OG projects
  to its own FG (item 14: the asymptote is an input). `DoneBy` is when the
  curve comes within one point of it. A fit that fails (fewer than two
  readings above the FG, or not falling) gives no projection, not an error.
- **Not yet readings:** maturation and conditioning measurements.

## 19. Batch logbook: fermentation events — **decided**

The **Eventos** card of screen 04 (`batch.Event`), stored in `batch_event`
and reported by `batch.NewReport` (`FermentationReport.Events`).

- **Kinds:** pitch, krausen (with blow-off), dry hop, diacetyl rest, cold
  crash. Maturation (racking, additions) and incidents are separate work
  (ROADMAP).
- **Plan in days, actual in times:** the plan is a range of days Dn from the
  brew day (`StartDay`, `EndDay`, both included), so it follows the brew
  day if that date moves. What happened is a start and an end time, either
  of them zero while not yet. The status (pending, current, done) comes
  from the times, as for the brew-day steps, and so do the actual days.
- **Pitch details on the pitch event:** quantity in grams (two 11.5 g packs
  are 23 g), generation, hydrated, temperature. There is at most one pitch
  per batch, and it is the "A registrar depois" yeast line
  (`BrewReport.Pitch`). The pitch time stays the pitching step's (item 18).
- **Dry hop by index:** a dry hop event refers to a dry hop of the recipe
  version the batch brews by its index, like a boil hop addition (item 17).
  Name and amount come from the recipe. There is at most one event per hop.
- **Target temperature:** an event in progress (started, not ended) with a
  temperature, other than the pitch, replaces the yeast's range with that
  temperature ±1 °C (`TargetEvent` names it). A planned event that has not
  started does not change it: the target follows what was done. The 1 °C
  tolerance is a choice, not a source.

## 20. Batch logbook: end of fermentation — **decided**

The "Confirmar o fim da fermentação" card of screen 05, derived by
`batch.NewReport` (`FermentationReport.Stability`, `FinalGravity`). Nothing
new is stored.

- **Equal readings:** two corrected gravities within half a point
  (0.0005 SG), the same reading at three decimals. A hydrometer reading is
  typed at three decimals, so it must match exactly; a refractometer reading
  through Terrill's formula never repeats exactly. Readings are compared
  corrected, so the two instruments can be mixed.
- **Two to three days apart:** at least two calendar days (`batch.Date`)
  between the readings, with no upper limit. The latest fermentation reading
  (or the final-gravity point) is compared with the most recent reading
  taken that far back. A reading in between, one day before, is skipped,
  but a later reading still two days back is used, so a beer still dropping
  is not stable. The OG point is never compared.
- **Final gravity:** a measurement with the final point, at any stage (the
  fermentation, or maturation after racking), corrected like a reading
  (Terrill against the OG for Brix). It joins the readings and is compared
  with the recipe's FG. It is not held back until the readings are stable:
  the app suggests it.

## 21. Batch logbook: carbonation — **decided**

The "2 · Carbonatar" card of screen 05 (`batch.Carbonation`), stored in
`batch_carbonation` and reported by `batch.NewReport` (`CarbonationReport`),
together with the style's target carbonation range (`style.Style.Carbonation`).

- **One carbonation record per batch:** mirrors the single segmented toggle on
  screen 05 ("Barril · forçada" / "Garrafa · priming") and the roadmap ("keg or
  bottles"), keyed by `batch_id` (`SaveCarbonation` / `DeleteCarbonation`).
- **Style target ranges:** BJCP 2021 Vital Statistics does not include numeric
  volumes of CO₂, so `carbonation_min` and `carbonation_max` live in
  `seed/style_overrides.csv` and are compiled into `seed/style_insert.sql` by
  `cmd/stylegen` (see `seed/TODO.md`). `style.Style.CheckCarbonation` checks
  against the range without changing `style.Style.Check` or `Result.InStyle`,
  since recipes do not plan carbonation.
- **Forced carbonation:** stores gauge pressure (in bar), beer temperature (in
  °C), optional elevation override (in meters) and optional duration in days.
  When elevation is omitted, `CarbonationReport` falls back to
  `rec.Equipment.ElevationInMeters` and computes volumes of CO₂ with
  `pressure.VolumesOfCarbonationAtElevation`.
- **Bottle priming:** stores target volumes of CO₂, priming sugar (`sucrose` or
  `dextrose`), optional highest fermentation temperature, optional beer volume
  and optional duration in days. When omitted, `CarbonationReport` falls back
  to the highest temperature measured in `FermentationStage` and to the
  `FermenterPoint` volume (else `rec.Equipment.BatchSize`). If no fermentation
  temperature is available, `ResidualCO2` and `PrimingSugar` remain nil while
  `Volumes` and `Verdict` are still reported.

## 22. Batch logbook: packaging — **decided**

The "3 · Envasar" card of screen 05 (`batch.Packaging`), stored in
`batch_packaging` and reported by `batch.NewReport` (`PackagingReport`).

- **Single source of truth for the date:** `Batch.PackagedOn` already records
  the packaging day and drives `Batch.Status` (`conditioning`). `batch_packaging`
  does not duplicate it; `PackagingReport` reads `Batch.PackagedOn` and derives
  its day `Dn` from `Batch.BrewedOn` (`eventDay`).
- **One packaging record per batch:** keyed by `batch_id` (`SavePackaging` /
  `DeletePackaging`), like `batch_carbonation`, holding optional keg volume,
  paired bottle count and bottle size, optional losses and optional batch label.
  At least one of keg volume, bottles, losses or label must be set.
- **Bottles and total volume:** `BottleCount` and `BottleSize` must be set or
  omitted together; `PackagingReport` computes `BottleVolume`
  (`BottleCount × BottleSize`) and `TotalVolume` (`KegVolume + BottleVolume`).
- **Losses fallback:** `Packaging.Losses` accepts zero (`0 L`) explicitly to
  override the fallback. When omitted (`nil`), `PackagingReport.Losses` derives
  `fermenter − TotalVolume` from the `FermenterPoint` measurement when present
  and non-negative; it never falls back to the recipe's planned `BatchSize` and
  never reports negative losses.

## 23. Batch logbook: conditioning — **decided**

The "Condicionamento" card of screen 05 (`batch.Conditioning`), stored in
`batch_conditioning` and reported by `batch.NewReport` (`ConditioningReport`).

- **Single source of truth for the start date:** conditioning begins on
  `Batch.PackagedOn`, which already drives `Batch.Status` (`conditioning`).
  `batch_conditioning` does not duplicate it.
- **One conditioning record per batch:** keyed by `batch_id`
  (`SaveConditioning` / `DeleteConditioning`), holding optional target duration
  (`Days`), optional conditioning temperature (`Temperature`), optional explicit
  completion day (`EndedOn`, midnight UTC via `batch.Date`) and optional notes
  (`Notes`). At least one of them must be set.
- **Fallbacks from carbonation:** when `Conditioning.Days` is zero,
  `ConditioningReport.Days` falls back to `Carbonation.Days` when positive.
  When `Conditioning.Temperature` is nil, `ConditioningReport.Temperature`
  falls back to `Carbonation.Temperature` for forced carbonation only (for
  bottle priming, `Carbonation.Temperature` is the highest fermentation
  temperature used to estimate residual CO₂, not the conditioning temperature).
- **Automatic and explicit completion:** `ConditioningReport.Status` becomes
  `done` as soon as `Conditioning.EndedOn` is set, `Batch.CompletedOn` is set,
  or `now` reaches `ReadyOn` (`PackagedOn + Days`). Without an explicit
  `EndedOn`, the effective `EndedOn` is the earlier of `ReadyOn` and
  `Batch.CompletedOn` so historical reports stop advancing once conditioning
  finishes. `Progress` is `1.0` when `done`, `ElapsedDays / Days` while
  `current` with a positive duration, and `nil` otherwise.

## 24. Batch logbook: batch result — **decided**

The "Resultado do lote" card of screen 05, derived by `batch.NewReport`
(`ResultReport`). Nothing new is stored.

- **Requires `FinalPoint`:** `ResultReport` reports planned vs. actual OG, FG,
  ABV, ABW and apparent attenuation (`Comparison` fields). Actual ABV, ABW and
  attenuation stay `nil` until a `FinalPoint` measurement is recorded; they do
  not fall back to in-progress fermentation readings, which already live in
  `FermentationReport`.
- **OG fallback:** when `FinalPoint` is recorded without an `OriginalPoint`
  measurement, actual strength is computed from the recipe's planned OG
  (`stats.Gravity.Original`) while keeping `OriginalGravity.Actual` nil,
  consistent with `FermentationReport` (item 18) and `log.finalGravity`
  (item 20).
- **Degenerate inputs guarded:** `alcohol.CalculateStrength` produces `NaN` at
  OG = 1.000 and `±Inf` or invalid values at OG ≥ 1.775. `ResultReport` guards
  `OG ≤ 1.000 || OG ≥ 1.775` and non-finite outputs, leaving actual strength
  `nil` (as `BrewReport.Efficiency` does).
- **App responsibilities:** formatting deltas (e.g., `+0,2 pp`) and rendering
  the beer color swatch (from `Recipe.Stats().Color`) remain in the app
  (item 17).

## 25. Batch logbook: tasting — **decided**

The "4 · Degustação" card of screen 05 (`batch.Tasting`), stored in
`batch_tasting` and reported by `batch.NewReport` (`TastingReport`), which also
feeds the "Concluído · nota" badge on screen 01.

- **One tasting record per batch:** keyed by `batch_id` (`SaveTasting` /
  `DeleteTasting`), like `batch_carbonation`, `batch_packaging` and
  `batch_conditioning`. All fields are optional so notes or partial scores can
  be saved progressively, and at least one field must be set.
- **Scores in `[0, 5]`:** appearance, aroma, flavor, body, carbonation and an
  optional explicit overall score are `*float64` (stored as `DOUBLE PRECISION`,
  `NULL` when omitted) so an explicit `0` round-trips as `0`, not `NULL`. Any
  finite value in `[0, 5]` is accepted (supporting half-point steps like `4.5`
  and decimal overall ratings like `4.2`); step increments belong to the app.
- **Overall score fallback:** when `Tasting.Overall` is omitted (`nil`),
  `TastingReport.Overall` derives the unrounded arithmetic mean of the scored
  criteria (e.g., `(5 + 4 + 4.5 + 4 + 4) / 5 = 4.3` on screen 05), remaining
  `nil` when no criterion is scored. When set, `Tasting.Overall` overrides the
  mean directly.
- **Tasting date and age:** `Tasting.TastedOn` is a day at midnight UTC
  (`batch.Date`). When omitted on a recorded tasting, `TastingReport.TastedOn`
  falls back to `Batch.CompletedOn` without mutating the batch. `TastingReport`
  derives `Day` (`Dn` from `Batch.BrewedOn`) and `DaysAfterPackaging` (whole
  days from `Batch.PackagedOn` when `TastedOn >= PackagedOn`, e.g. `21` days ->
  "3 semanas após o envase" on screen 05); relative formatting belongs to the
  app.

## 26. Batch logbook: maturation — **decided**

The optional "Maturação" card of screen 04 (`batch.Maturation` and
`batch.MaturationAddition`), stored in `batch_maturation` and
`batch_maturation_addition` and reported by `batch.NewReport`
(`MaturationReport`).

- **One maturation record per batch:** keyed by `batch_id` (`SaveMaturation` /
  `DeleteMaturation`), holding optional vessel (`primary`, `secondary`,
  `barrel`), barrel details (`Barrel`, allowed for `barrel` only), start date
  (`StartedOn`, midnight UTC via `batch.Date`), target duration (`Days`),
  target/cellar temperature (`Temperature`), explicit completion day
  (`EndedOn`, requiring `StartedOn` and `EndedOn >= StartedOn`) and notes. At
  least one field must be set.
- **Completion vs. `ReadyOn`:** unlike conditioning (where beer stays in the
  keg/bottles and reaching `ReadyOn` marks it `done`), maturation physically
  keeps beer in the secondary vessel or barrel until moved or packaged.
  `MaturationReport.Status` becomes `done` only when `Maturation.EndedOn` is
  set or `Batch.PackagedOn` is set (on or after `StartedOn`). Once `now`
  reaches `ReadyOn` before then, `Status` stays `current`, `RemainingDays`
  reaches `0`, `Progress` clamps to `1.0`, and `ElapsedDays` keeps counting
  actual days in the vessel.
- **Maturation additions:** `batch.MaturationAddition` (`AddMaturationAddition`,
  `UpdateMaturationAddition`, `DeleteMaturationAddition`) supports both an
  optional link to a `recipe.SecondaryMisc` (`Misc *int`, falling back in the
  report to the recipe's name, amount and unit when omitted) and ad-hoc
  additions (required `Name`, optional paired `Amount` and `Unit` in `g`, `ml`,
  `item`). Multiple additions may reference the same `Misc` index (allowing
  split doses). `MaturationAdditionState` derives `AddedDay`, `RemovedDay` and
  `ContactDays` (stopping at `RemovedAt`, else `EndedOn` when done, else
  `now`).
- **pH, gravity and temperature reuse `batch_measurement`:** no separate pH
  table is added. `MaturationReport` surfaces `MaturationStage` measurements as
  `Readings` (gravity corrected like fermentation readings), `PHReadings`
  (with latest `PH` for sour beers) and latest `Temperature` checked against
  `Maturation.Temperature ± 1 °C`. `MaturationReport.Active` is true whenever
  a maturation record, maturation addition or maturation-stage measurement
  exists, keeping inactive batches cleanly idle even after packaging.
