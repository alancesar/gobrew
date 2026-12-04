# Roadmap

What the "gobrew — Diário de bordo" wireframes in Paper ask for, compared with
what the repository has today.

The wireframes are these screens:

- Desktop: 01 Receitas, 02 Dashboard da receita, 03 Brassagem (D0),
  04 Fermentação & maturação, 05 Envase & degustação, 09 Copos por estilo.
- Mobile: 06 Receitas, 07 Dashboard, 08 Brassagem rápida ("Nova medição").

They describe a full brewing logbook app. Today gobrew is only a calculation
library (`pkg/measure`, `pkg/recipe`, `pkg/numeric`), plus the PostgreSQL seed
for the catalogs in `seed/` (styles, hops, fermentables, glassware). The HTTP
API was removed in `ac630c0`. There is no persistence, no app, and no notion of
a recipe, a batch or a logbook.

Legend: ✅ exists · 🟡 partial · ❌ missing. The number in brackets is the
screen.

## 1. Calculations (`pkg/`)

| Feature | State | Notes |
|---|---|---|
| OG / FG from fermentables, efficiency and attenuation (02) | ✅ | `fermentable.List.ExpectedGravity` |
| Pre-boil gravity (02, 03) | ✅ | `fermentable.List.ExpectedPreBoilGravity` |
| Color in SRM / EBC, Morey (02) | ✅ | `fermentable.List.ExpectedColor`, `color.Color` |
| Beer swatch, interpolated shade (02, 09) | ✅ | `color.Color.RGB8` |
| ABV, ABW, apparent attenuation (02, 04, 05) | ✅ | `alcohol.CalculateStrength` |
| IBU by Tinseth, Rager and Daniels (02 "Amargor por fórmula") | ✅ | `hop.Hops.ExpectedBitterness` |
| IBU by Garetz, with altitude (02, "em breve") | 🟡 | `expectedGaretzBitterness` exists but is not a `Method` (TODO.md, item 5) |
| Refractometer with WCF (04, 08) | 🟡 | `density.RefractometerCorrection` covers fermenting wort. Missing: Brix → SG for unfermented wort divided by the WCF (pre-boil reading in 08). Check that the correction is Terrill's, as the screen says |
| Forced carbonation: pressure, temperature, altitude → vol CO₂ (05) | ✅ | `pressure.VolumesOfCarbonationAtElevation` |
| Bottle priming (05 "Garrafa · priming", "em breve") | ❌ | Sugar amount for a target vol CO₂ |
| BU:GU ratio and the malty ↔ hoppy scale (02) | ❌ | IBU ÷ gravity units |
| GU and % of grist per fermentable (02) | ❌ | `points` is private and only returns the total |
| IBU per hop addition (02) | ❌ | Only the total is returned |
| "No estilo" check against the BJCP ranges (02) | ❌ | Ranges exist in `seed/style_*.sql`; there is no Go `Style` type |
| Brewhouse efficiency "até aqui", from real volume and gravity (03) | ❌ | |
| Fermentation projection down to the FG (04) | ❌ | |
| Metric / imperial toggle (all) | 🟡 | Units and conversions exist; there is no user preference |

## 2. Domain model and persistence (all ❌)

- **Recipe**: name, BJCP style, fermentables, hops (boil or dry hop), yeast,
  notes. There is no `yeast` package (lab, product, attenuation, amount,
  temperature range, dry or liquid, starter).
- **Equipment profile** (02 "Trocar perfil"): final volume, pre-boil volume,
  efficiency, boil time, default IBU formula.
- **Batch** (#07): number, status (Planejado, Brassagem hoje,
  Fermentando · Dn, Condicionando, Concluído · nota), dates.
- **Pre-brew checklist** (02 "Antes da brassagem") and estimated cost.
- **Catalogs** (sidebar "Catálogos"): styles, hops, fermentables and glassware
  are seeded in SQL, with no Go access. There is no yeast catalog and no
  search (01 "Buscar receita, estilo ou ingrediente").
- **Glassware per style** (09): `style.glassware_id` is seeded. The default
  glass for the 59 styles without one is not modeled.

## 3. Batch logbook (all ❌ unless noted)

### Brew day (03, 08)

- The 7 steps, Preparação to Inoculação, each with a time and a status.
- Boil timer with pause and "Concluir etapa", and the additions by minute
  (hops, Whirlfloc, chiller) with the time each one was added.
- **Measurements** ("Registros do dia", "Nova medição"): time, step and value
  (volume, temperature, pH, gravity), recorded in any order.
- **Planned vs. actual**: pre-boil volume and gravity, OG, fermenter volume.
- "A registrar depois": post-boil volume, real OG, yeast and pitch.
- **Incidents** ("Registrar ocorrência ou foto").

### Fermentation and maturation (04)

- **Readings**: day Dn, date and time, instrument (refractometer or
  hydrometer), raw reading, corrected SG, temperature, note.
- Summary: today's gravity, apparent attenuation against the expected one,
  ABV so far, temperature against the target range.
- **Events**, planned or done, over a range of days: inoculation,
  krausen / blow-off, dry hop ("Registrar entrada"), diacetyl rest, cold
  crash.
- Fermentation curve: readings, projection, temperature and event bands.
- **Maturation** (optional): racking, barrel, additions (fruit, coffee,
  vanilla), pH for sour beers.
- **Incidents** ("Ocorrências"): title, day, description, severity, photo.

### Packaging and tasting (05)

- End of fermentation: two equal readings 2 to 3 days apart mark it
  "Estável", then the FG is recorded.
- 🟡 Carbonation: the calculation exists (section 1). Missing: the step itself,
  keg or bottles, and the style's target vol CO₂.
- **Packaging**: date, keg volume, bottles × size, losses, batch label.
- **Conditioning**: progress and notes.
- **Batch result**: real ABV against the expected one, ABW, attenuation,
  OG → FG.
- **Tasting**: scores for appearance, aroma, flavor, body and carbonation, an
  overall score out of 5, impressions and "Na próxima vez".

## 4. App (all ❌)

- Recipe list (01, 06): filters by style and status, list or grid view,
  "Em andamento" cards, recipe and batch counters.
- BeerXML import (01).
- New recipe, duplicate recipe, new batch (02).
- Batch list (sidebar "Lotes", tab "Lotes").
- Calculators page (sidebar "Calculadoras"), mostly backed by the library.
- User preferences: units and locale (pt-BR).
- Mobile layout with a bottom navigation bar and a "+" button (06–08).

## Suggested order

1. Library: BU:GU, GU and IBU per item, a Garetz `Method`, priming,
   pre-boil refractometer reading, a `Style` type with range checks, a
   `yeast` package.
2. Domain model and persistence: recipe, equipment, batch, measurements,
   events, incidents, tasting.
3. API, then the web and mobile app.
