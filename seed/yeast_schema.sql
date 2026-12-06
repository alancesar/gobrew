-- Yeast catalog schema (PostgreSQL).
--
-- Column names follow gobrew/pkg/catalog.Yeast and recipe_yeast. From yeasts.csv
-- of beer-analytics:
--   "lab"                -> laboratory_id (yeast_laboratory)
--   "brand"              -> brand (the laboratory's range: LalBrew, Safale)
--   "product_id"         -> product (the code, e.g. WLP001)
--   "type"               -> type_id (yeast_type: Ale, Lager, Wheat, Brett & Bacteria,
--                           Wine & Cider)
--   "form"               -> form (yeast.Form: dry or liquid)
--   "min_temperature"    -> temperature_min_c
--   "max_temperature"    -> temperature_max_c
--   "attenuation"        -> attenuation_min / attenuation_max (decimal fraction; the
--                           source gives one value, so min = max)
--   "flocculation"       -> flocculation (yeast.Flocculation)
--   "tolerance"          -> alcohol_tolerance (level)
--   "tolerance_percent"  -> alcohol_tolerance_abv (decimal fraction)
-- From BrewUnited's yeast database, where a note matches the yeast:
--   "Notes"              -> description and best_for (its "Best for:" line)
--
-- Values the sources do not give are NULL.

BEGIN;

CREATE TABLE yeast_laboratory (
    id   SMALLINT PRIMARY KEY,
    name TEXT     NOT NULL UNIQUE
);

CREATE TABLE yeast_type (
    id   SMALLINT PRIMARY KEY,
    name TEXT     NOT NULL UNIQUE
);

CREATE TABLE yeast (
    id                    BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug                  TEXT         NOT NULL UNIQUE
                                       CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name                  TEXT         NOT NULL,
    laboratory_id         SMALLINT     NOT NULL REFERENCES yeast_laboratory (id),
    brand                 TEXT,
    product               TEXT,
    type_id               SMALLINT     NOT NULL REFERENCES yeast_type (id),
    form                  TEXT         NOT NULL CHECK (form IN ('dry', 'liquid')),
    temperature_min_c     NUMERIC(4,1),
    temperature_max_c     NUMERIC(4,1),
    attenuation_min       NUMERIC(4,3) CHECK (attenuation_min >= 0 AND attenuation_min < 1),
    attenuation_max       NUMERIC(4,3) CHECK (attenuation_max >= 0 AND attenuation_max < 1),
    flocculation          TEXT         CHECK (flocculation IN ('low', 'medium low', 'medium',
                                                               'medium high', 'high', 'very high')),
    alcohol_tolerance     TEXT         CHECK (alcohol_tolerance IN ('low', 'medium', 'high', 'very high')),
    alcohol_tolerance_abv NUMERIC(4,3) CHECK (alcohol_tolerance_abv > 0 AND alcohol_tolerance_abv < 1),
    description           TEXT,
    best_for              TEXT,
    CHECK (temperature_min_c <= temperature_max_c),
    CHECK (attenuation_min <= attenuation_max)
);

CREATE INDEX yeast_laboratory_id_idx ON yeast (laboratory_id);
CREATE INDEX yeast_type_id_idx       ON yeast (type_id);

COMMENT ON COLUMN yeast.slug                  IS 'Stable unique identifier, independent of id';
COMMENT ON COLUMN yeast.brand                 IS 'Range of the laboratory the yeast is sold under, e.g. LalBrew';
COMMENT ON COLUMN yeast.product               IS 'Code the laboratory sells the yeast as, e.g. WLP001';
COMMENT ON COLUMN yeast.temperature_min_c     IS 'Lowest fermentation temperature, in °C';
COMMENT ON COLUMN yeast.temperature_max_c     IS 'Highest fermentation temperature, in °C';
COMMENT ON COLUMN yeast.attenuation_min       IS 'Lowest apparent attenuation, as a decimal fraction';
COMMENT ON COLUMN yeast.attenuation_max       IS 'Highest apparent attenuation, as a decimal fraction';
COMMENT ON COLUMN yeast.alcohol_tolerance     IS 'Alcohol tolerance level';
COMMENT ON COLUMN yeast.alcohol_tolerance_abv IS 'Alcohol tolerance, as a decimal fraction of alcohol by volume';
COMMENT ON COLUMN yeast.best_for              IS 'Styles the yeast suits, as free text';

COMMIT;
