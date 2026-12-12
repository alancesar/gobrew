-- Yeast catalog schema (PostgreSQL).
--
-- Column names follow gobrew/pkg/catalog.Yeast and recipe_yeast. From the yeast
-- pages of beer-analytics (seed/yeast_pages.csv):
--   title "Lab · Name"   -> laboratory_id (yeast_laboratory) and name
--   title code           -> product (the code, e.g. WLP001)
--   URL /yeasts/{type}/  -> type_id (yeast_type: Ale, Lager, Wheat, Brett & Bacteria,
--                           Wine & Cider)
--   "Form"               -> form (yeast.Form: dry or liquid)
--   "Temperature"        -> temperature_min_c, temperature_max_c
--   "Attenuation"        -> attenuation_min / attenuation_max (decimal fraction; the
--                           site gives one value, so min = max)
--   "Flocculation"       -> flocculation (yeast.Flocculation)
--   "Tolerance"          -> alcohol_tolerance (a level) or alcohol_tolerance_abv (a
--                           percentage, as a decimal fraction)
--   "Profile"            -> description
-- From the site's yeast list:
--   search terms         -> alt_names (other names of the yeast)
--
-- Values the site does not give are NULL.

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
    alt_names             TEXT[]       NOT NULL DEFAULT '{}',
    description           TEXT,
    CHECK (temperature_min_c <= temperature_max_c),
    CHECK (attenuation_min <= attenuation_max)
);

CREATE INDEX yeast_laboratory_id_idx ON yeast (laboratory_id);
CREATE INDEX yeast_type_id_idx       ON yeast (type_id);
CREATE INDEX yeast_alt_names_idx     ON yeast USING GIN (alt_names);

COMMENT ON COLUMN yeast.slug                  IS 'Stable unique identifier, independent of id';
COMMENT ON COLUMN yeast.product               IS 'Code the laboratory sells the yeast as, e.g. WLP001';
COMMENT ON COLUMN yeast.temperature_min_c     IS 'Lowest fermentation temperature, in °C';
COMMENT ON COLUMN yeast.temperature_max_c     IS 'Highest fermentation temperature, in °C';
COMMENT ON COLUMN yeast.attenuation_min       IS 'Lowest apparent attenuation, as a decimal fraction';
COMMENT ON COLUMN yeast.attenuation_max       IS 'Highest apparent attenuation, as a decimal fraction';
COMMENT ON COLUMN yeast.alcohol_tolerance     IS 'Alcohol tolerance level';
COMMENT ON COLUMN yeast.alcohol_tolerance_abv IS 'Alcohol tolerance, as a decimal fraction of alcohol by volume';
COMMENT ON COLUMN yeast.alt_names             IS 'Other names of the yeast, e.g. Four Square for Voyager';

COMMIT;
