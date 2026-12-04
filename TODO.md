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
adjustment, by analogy with Daniels. That is an extrapolation, not a
citation: whether Rager's original article (Zymurgy, special issue 1990)
dilutes the gravity by a pre-boil volume, as the notes do, was not checked.

What already matched and was confirmed by the book: Daniels' constant 7489,
the whole-hop table (`[min, max)` ranges), the gravity adjustment
`max(0, (GB − 1.050) / 0.2)`, and the metric constant 1000 (equation IBU #2).
Rager's utilization and constant 7462 and Tinseth's factors are not in the
book and were kept as they were. Unit conversions use avoirdupois ounces and
US gallons, the units of the book.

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
- [ ] Not done: no pre-boil volume input.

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
- [ ] **Tinseth with the average boil gravity — not covered by the book.**
      Kept the end-of-boil gravity, consistent with the other methods.
- [x] Daniels: pellet column in the utilization table, citing table 9.3.
- [ ] **Tinseth +10% for pellets — rejected.** The book has no Tinseth
      formula and only says the whole/pellet difference "may range from
      25 percent to undetectable"; no source by Tinseth was found. The README
      says Tinseth ignores the hop form.
- [x] The README now says the formulas follow the book wherever it covers
      them, and no longer mentions the removed HTTP API.

## 5. Garetz — partly from the book

- [x] **Followed from the book:** the hop concentration factor uses
      `(final vol. ÷ boil vol.) × IBU / 260 + 1`. The "desired IBU" is solved
      by fixed-point iteration instead of the hard-coded 25.
- [x] Elevation is an input (`ElevationInMeters`, 0 = sea level) instead of
      the hard-coded 2500 ft. The book only says altitude matters above about
      3,000 ft; the temperature factor comes from Garetz's own book, which was
      not checked.
- [x] **Rejected:** computing the boil gravity from a pre-boil volume and the
      final OG (same reason as item 1). The boil gravity is the end-of-boil
      gravity.
- [x] Gravity factor clamped at 1 at or below 1.050, applying the book's rule
      for C_gravity ("can never be less than 1.0"). The book does not cover
      Garetz's own gravity factor.
- [x] Utilization clamped at 0 for very short boils.
- [x] Final volume: Garetz now uses the larger of the end-of-boil and
      fermenter volumes (`finalVolume`, item 6), for V_gal and for the
      concentration factor, so the factor is never below 1. Before, it used
      the fermenter volume, and wort lost after the boil gave a factor
      below 1. The tests use a concentrated boil topped up (5 → 6.5 gal),
      and a new case covers wort lost after the boil (6.5 → 5 gal).
- [ ] Still open: add a `GaretzMethod` (needs an elevation input in
      `Hops.ExpectedBitterness`).

## 6. Final volume V — **followed from the book** (not in the notes)

- [x] `Hops.ExpectedBitterness` takes the end-of-boil volume again and the
      formulas use the larger of it and the batch size (`finalVolume`), as
      the book defines `V_gal`. Water added after the boil dilutes the
      bitterness; wort lost after the boil does not concentrate it. Applied to
      Daniels (book) and, by the same reasoning, to Rager, Tinseth and
      Garetz.
- [x] Test: `TestHops_ExpectedBitterness_UsesLargerFinalVolume`.

## 7. Daniels' hop concentration factor — **still open** (from the book)

The book recommends multiplying the denominator of equation IBU #1 by the hop
concentration factor for every boil addition when part of the wort is boiled
or the target is above 50 IBU. It presents it as an optional refinement, so
the default Daniels result does not include it yet.

- [ ] Decide whether to apply it by default or as an option.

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

- [ ] Optional: document in the README that the MCU → SRM estimate is
      approximate and cite table 7.10 as the book's guidance.
