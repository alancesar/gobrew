# TODO

Pending work to align the IBU formulas in `pkg/recipe/hop` (and the README)
with the reference notes *IBU Formulas* and *Fórmulas Simplificadas*.

Reference example used below: 1 oz of hops, 5% alpha acids (0.05), 60 min
boil, boil volume (pre-boil) 6 US gal, final batch volume 5 US gal.

| Case     | Formula          | Notes | Library today | Status |
|----------|------------------|-------|---------------|--------|
| OG 1.050 | Tinseth          | 17.3  | 17            | ok     |
| OG 1.050 | Rager            | 23.0  | 23            | ok     |
| OG 1.050 | Daniels (whole)  | 18.0  | 18            | ok     |
| OG 1.050 | Daniels (pellet) | 22.5  | 18            | wrong  |
| OG 1.080 | Tinseth          | 13.2  | 13            | ok     |
| OG 1.080 | Rager            | 21.2  | 20            | wrong  |
| OG 1.080 | Daniels (whole)  | ≈16.6 | 16            | wrong  |

What already matches: Rager utilization and constant 7462, Daniels constant
7489 and whole-hop table (`[min, max)` ranges), the gravity adjustment
`max(0, (GB − 1.050) / 0.2)`, Tinseth's bigness and boil time factors, and
Tinseth in metric units (constant 1000), which is equivalent to 7490 in US
units. Unit conversions use avoirdupois ounces (28.35 g) and US gallons
(3.785 L).

## 1. Gravity boiling must use the pre-boil volume

**Where:** `calculateGravityBoiling` in `pkg/recipe/hop/bitterness.go`,
`Hops.ExpectedBitterness` in `pkg/recipe/hop/hop.go`.

The notes define:

$$GB = \frac{(OG-1) \times V_b}{V_f} + 1$$

- *OG* = original gravity of the final batch
- *V<sub>b</sub>* = final batch volume (post-boil)
- *V<sub>f</sub>* = boil volume of the wort (**pre-boil**)

So GB < OG: the wort is more diluted during the boil than at the end.

The library has no pre-boil volume. It takes `wortGravity` and `wortVolume`
at the **end** of the boil, and `batchSize`. For a boil with no water added
afterwards, GB = OG, so the gravity adjustment is overestimated:

- OG 1.080: notes give GB 1.0667 and GA 0.083; the library gives GB 1.080 and
  GA 0.15. Rager comes out 20 IBU instead of 21.2.

- [ ] Change the inputs of `ExpectedBitterness` to: original gravity of the
      final batch, boil (pre-boil) volume and final batch volume.
- [ ] Compute GB as `(OG − 1) × Vb / Vf + 1`.
- [ ] Rename parameters and update the doc comments in `hop.go` and
      `bitterness.go`.
- [ ] Add tests with the reference example at OG 1.050 (GA = 0) and OG 1.080
      (GB 1.0667, GA 0.083, Rager ≈ 21.2).

## 2. Bug: gravity is diluted twice when water is added after the boil

**Where:** `pkg/recipe/hop/bitterness.go`, `calculateGravityBoiling`.

Today `GB = (wortGravity − 1) × batchSize / wortVolume + 1`, where
`wortGravity` is already the gravity at the end of the boil. Multiplying it by
`batchSize / wortVolume` (> 1 when water is added) pushes GB **above** the
real boil gravity.

Example: boil 3 gal at 1.100, top up to 6 gal (final OG 1.050).

- Real boil gravity: 1.100 → GA 0.25.
- Library: `0.1 × 6 / 3 + 1 = 1.200` → GA 0.75, so Rager and Daniels come out
  about 30% too low.

- [ ] Fixed by item 1 (the formula takes the final batch OG, not the
      end-of-boil gravity).
- [ ] Add a regression test for a top-up batch.

## 3. Daniels: pellet utilization column

**Where:** `pkg/recipe/hop/daniels.go`.

The notes have separate utilization columns for whole hops and pellets. The
library only has the whole-hop column and ignores `Hop.Form`.

| Min (min) | Max (min) | Whole | Pellets |
|-----------|-----------|-------|---------|
| 0         | 10        | 0.05  | 0.06    |
| 10        | 20        | 0.12  | 0.15    |
| 20        | 30        | 0.15  | 0.19    |
| 30        | 45        | 0.19  | 0.24    |
| 45        | 60        | 0.22  | 0.27    |
| 60        | 75        | 0.24  | 0.30    |
| 75        | —         | 0.27  | 0.34    |

- [ ] Add a pellet table and pick it by `addition.Form`.
- [ ] Test: reference example with pellets at OG 1.050 → ≈ 22.5 IBU.
- [ ] Document the pellet column in the README.

## 4. README

**Where:** `README.md`, section *IBU formulas*.

- [ ] Gravity boiling: describe *sg* as the original gravity of the final
      batch and *V<sub>f</sub>* as the pre-boil boil volume (today: "at the
      end of the boil").
- [ ] Tinseth: describe *sg* as the wort gravity, ideally the average boil
      gravity, with OG as an approximation.
- [ ] Daniels: add the pellet column to the utilization table.
- [ ] Optional: mention Tinseth's suggestion of about +10% utilization for
      pellets (not part of the formula; decide whether to implement it).

## 5. Garetz (not in the notes)

**Where:** `pkg/recipe/hop/garetz.go`.

Not covered by the reference notes and not exposed through `Method`.

- [ ] Take `desiredIBU` and elevation as inputs instead of the hard-coded
      constants, then add a `GaretzMethod` (existing TODO in the code).
- [ ] Check that its boil gravity is consistent with item 1: it computes
      `(batchSize / wortCollected) × (sg − 1) + 1`, which is right only if
      `wortCollected` is the pre-boil volume and `sg` the final batch OG.
- [ ] Check whether the gravity factor should be clamped at 1 when the boil
      gravity is at or below 1.050, as in Rager and Daniels.
