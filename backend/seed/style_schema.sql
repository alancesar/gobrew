-- Beer style catalog schema (PostgreSQL), BJCP 2021 Style Guidelines.
--
-- Column names follow the gobrew measure and recipe types:
--   og_min / og_max / fg_min / fg_max -> density.Density in SG, as returned by
--                                        fermentable.List.ExpectedGravity
--   color_min / color_max             -> color.Color in SRM, as returned by
--                                        fermentable.List.ExpectedColor (EBC is
--                                        SRM x 1.97, the ebcPerSRM factor of the color
--                                        package, so it is not stored)
--   alcohol_by_volume_min / _max      -> alcohol.Strength.AlcoholByVolume, decimal
--                                        fraction: 0.042 means 4.2%
--   bitterness_min / bitterness_max   -> IBU, as returned by hop.Hops.ExpectedBitterness
--   carbonation_min / carbonation_max -> target dissolved CO₂, in volumes of CO₂
--
-- style_category and style_tag are filled by style_insert.sql, from the guidelines;
-- glassware is filled here; the shaker is the default glass. style_category.id is the BJCP category number, the first
-- two digits of bjcp_id. Local styles (Appendix B, bjcp_id X1-X5) belong to no
-- category; suggested_category_id is the category the guidelines suggest entering
-- them in.
--
-- bjcp_id is not unique: 21B and 27A group several sub-styles.

BEGIN;

CREATE TABLE style_category (
    id   SMALLINT PRIMARY KEY CHECK (id BETWEEN 1 AND 99),
    name TEXT     NOT NULL UNIQUE
);

CREATE TABLE glassware (
    id         SMALLINT PRIMARY KEY,
    slug       TEXT     NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name       TEXT     NOT NULL UNIQUE,
    is_default BOOLEAN  NOT NULL DEFAULT false
);

CREATE TABLE style (
    id                         BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug                       TEXT         NOT NULL UNIQUE
                               CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    bjcp_id                    VARCHAR(3)   NOT NULL CHECK (bjcp_id ~ '^([0-9]{2}[A-Z]|X[1-9])$'),
    category_id                SMALLINT     REFERENCES style_category (id),
    suggested_category_id      SMALLINT     REFERENCES style_category (id),
    name                       TEXT         NOT NULL,
    country                    CHAR(3)      CHECK (country ~ '^[A-Z]{3}$'),
    alcohol_by_volume_min      NUMERIC(5,4) CHECK (alcohol_by_volume_min BETWEEN 0 AND 1),
    alcohol_by_volume_max      NUMERIC(5,4) CHECK (alcohol_by_volume_max BETWEEN 0 AND 1),
    og_min                     NUMERIC(4,3) CHECK (og_min >= 1),
    og_max                     NUMERIC(4,3) CHECK (og_max >= 1),
    fg_min                     NUMERIC(4,3) CHECK (fg_min > 0),
    fg_max                     NUMERIC(4,3) CHECK (fg_max > 0),
    bitterness_min             SMALLINT     CHECK (bitterness_min >= 0),
    bitterness_max             SMALLINT     CHECK (bitterness_max >= 0),
    color_min                  NUMERIC(4,1) CHECK (color_min >= 0),
    color_max                  NUMERIC(4,1) CHECK (color_max >= 0),
    carbonation_min            NUMERIC(3,2) CHECK (carbonation_min > 0),
    carbonation_max            NUMERIC(3,2) CHECK (carbonation_max > 0),
    vital_statistics_notes     TEXT,
    overall_impression         TEXT         NOT NULL,
    aroma                      TEXT         NOT NULL,
    appearance                 TEXT         NOT NULL,
    flavor                     TEXT         NOT NULL,
    mouthfeel                  TEXT         NOT NULL,
    comments                   TEXT,
    history                    TEXT,
    characteristic_ingredients TEXT,
    style_comparison           TEXT,
    introduction               TEXT,
    entry_instructions         TEXT,
    glassware_id               SMALLINT     REFERENCES glassware (id),
    CHECK ((category_id IS NULL) = (bjcp_id LIKE 'X%')),
    CHECK (suggested_category_id IS NULL OR category_id IS NULL),
    CHECK (alcohol_by_volume_min <= alcohol_by_volume_max),
    CHECK (og_min <= og_max),
    CHECK (fg_min <= fg_max),
    CHECK (bitterness_min <= bitterness_max),
    CHECK (color_min <= color_max),
    CHECK ((carbonation_min IS NULL) = (carbonation_max IS NULL)),
    CHECK (carbonation_min <= carbonation_max)
);

CREATE TABLE style_commercial_example (
    style_id BIGINT   NOT NULL REFERENCES style (id) ON DELETE CASCADE,
    position SMALLINT NOT NULL CHECK (position > 0),
    name     TEXT     NOT NULL,
    PRIMARY KEY (style_id, position)
);

CREATE TABLE style_tag (
    id   SMALLINT PRIMARY KEY,
    name TEXT     NOT NULL UNIQUE CHECK (name ~ '^[a-z]+(-[a-z]+)*$')
);

CREATE TABLE style_tags (
    style_id BIGINT   NOT NULL REFERENCES style (id) ON DELETE CASCADE,
    tag_id   SMALLINT NOT NULL REFERENCES style_tag (id),
    PRIMARY KEY (style_id, tag_id)
);

CREATE UNIQUE INDEX glassware_default_idx ON glassware (is_default) WHERE is_default;
CREATE INDEX style_category_id_idx ON style (category_id);
CREATE INDEX style_bjcp_id_idx     ON style (bjcp_id);
CREATE INDEX style_glassware_id_idx ON style (glassware_id);
CREATE INDEX style_tags_tag_id_idx ON style_tags (tag_id);

COMMENT ON COLUMN glassware.is_default        IS 'The glass served when the style recommends none, or there is no style; at most one';
COMMENT ON COLUMN style.slug                   IS 'Stable unique identifier, independent of id';
COMMENT ON COLUMN style.bjcp_id                IS 'BJCP 2021 style code; shared by sub-styles (21B, 27A); X1-X5 for local styles';
COMMENT ON COLUMN style.category_id            IS 'BJCP category; NULL for local styles (Appendix B)';
COMMENT ON COLUMN style.suggested_category_id  IS 'Category where a local style is entered, as suggested by the guidelines';
COMMENT ON COLUMN style.country                IS 'Country of origin, ISO 3166-1 alpha-3';
COMMENT ON COLUMN style.alcohol_by_volume_min  IS 'Lowest alcohol by volume, as a decimal fraction (alcohol.Strength.AlcoholByVolume)';
COMMENT ON COLUMN style.alcohol_by_volume_max  IS 'Highest alcohol by volume, as a decimal fraction (alcohol.Strength.AlcoholByVolume)';
COMMENT ON COLUMN style.og_min                 IS 'Lowest original gravity, in SG (density.Density)';
COMMENT ON COLUMN style.og_max                 IS 'Highest original gravity, in SG (density.Density)';
COMMENT ON COLUMN style.fg_min                 IS 'Lowest final gravity, in SG (density.Density)';
COMMENT ON COLUMN style.fg_max                 IS 'Highest final gravity, in SG (density.Density)';
COMMENT ON COLUMN style.bitterness_min         IS 'Lowest bitterness, in IBU';
COMMENT ON COLUMN style.bitterness_max         IS 'Highest bitterness, in IBU';
COMMENT ON COLUMN style.color_min              IS 'Lowest color, in SRM (color.Color)';
COMMENT ON COLUMN style.color_max              IS 'Highest color, in SRM (color.Color)';
COMMENT ON COLUMN style.carbonation_min        IS 'Lowest target carbonation, in volumes of CO₂';
COMMENT ON COLUMN style.carbonation_max        IS 'Highest target carbonation, in volumes of CO₂';
COMMENT ON COLUMN style.vital_statistics_notes IS 'Vital statistics given as text, or the ranges per variant (25B Saison)';
COMMENT ON COLUMN style.introduction           IS 'Introductory paragraph that precedes the style description in the BJCP guidelines';
COMMENT ON COLUMN style.entry_instructions     IS 'What a competition entrant must specify; sub-styles of 21B and 27A without their own inherit it from their parent';
COMMENT ON COLUMN style.glassware_id           IS 'Recommended glass; NULL for styles the glassware guide does not mention, which are served in the default glass';

INSERT INTO glassware (id, slug, name, is_default) VALUES
    (1, 'tumbler', 'Tumbler', false),
    (2, 'pint', 'Pint', false),
    (3, 'chalice', 'Chalice', false),
    (4, 'shaker', 'Shaker', true),
    (5, 'snifter', 'Snifter', false),
    (6, 'mug', 'Mug', false),
    (7, 'flute', 'Flute', false),
    (8, 'stange', 'Stange', false),
    (9, 'pilsner', 'Pilsner', false),
    (10, 'tulip', 'Tulip', false),
    (11, 'weizen', 'Weizen', false),
    (12, 'ipa-glass', 'IPA Glass', false),
    (13, 'stemmed', 'Stemmed', false),
    (14, 'oversized-wine', 'Oversized Wine', false),
    (15, 'seidel', 'Seidel', false),
    (16, 'beer-boot', 'Beer Boot', false),
    (17, 'taster', 'Taster', false);

COMMIT;
