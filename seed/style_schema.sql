-- Beer style catalog schema (PostgreSQL), BJCP 2015 Style Guidelines.
--
-- Column names follow the gobrew measure and recipe types:
--   JSON "og" / "fg" -> og_min / og_max / fg_min / fg_max (density.Density in SG, as
--                       returned by fermentable.List.ExpectedGravity)
--   JSON "srm"       -> color_min / color_max (color.Color in SRM, as returned by
--                       fermentable.List.ExpectedColor). JSON "ebc" is dropped: it is
--                       always SRM x 1.97, the ebcPerSRM factor of the color package
--   JSON "abv"       -> alcohol_by_volume_min / alcohol_by_volume_max
--                       (alcohol.Strength.AlcoholByVolume, decimal fraction: 0.042 means 4.2%)
--   JSON "ibu"       -> bitterness_min / bitterness_max (IBU, as returned by
--                       hop.Hops.ExpectedBitterness)
--   JSON "style"     -> name
--   JSON "bjcp_category"       -> category_id (style_category; id is the BJCP category
--                                 number, the first two digits of bjcp_id)
--   JSON "origin"              -> country (ISO 3166-1 alpha-3)
--   JSON "notes" of the ranges -> vital_statistics_notes (styles whose statistics vary
--                                 with the base beer keep NULL ranges)
--   JSON "notes" (top level)   -> introduction (the paragraph that opens some styles)
--   JSON "commercial_examples" -> style_commercial_example, in the original order
--   PDF "Entry Instructions"   -> entry_instructions (not in the JSON; taken from
--                                 2015_Guidelines_Beer.pdf)
--   PDF "Tags"                 -> style_tags (N:N with style_tag; not in the JSON)
--
--   Glassware guide             -> glassware_id (glassware; not in the JSON)
--
-- bjcp_id is not unique: 07C, 21B and 27A group several sub-styles.

BEGIN;

CREATE TABLE style_category (
    id   SMALLINT PRIMARY KEY CHECK (id BETWEEN 1 AND 99),
    name TEXT     NOT NULL UNIQUE
);

CREATE TABLE glassware (
    id   SMALLINT PRIMARY KEY,
    slug TEXT     NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name TEXT     NOT NULL UNIQUE
);

CREATE TABLE style (
    id                         BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug                       TEXT         NOT NULL UNIQUE
                               CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    bjcp_id                    CHAR(3)      NOT NULL CHECK (bjcp_id ~ '^[0-9]{2}[A-Z]$'),
    category_id                SMALLINT     NOT NULL REFERENCES style_category (id),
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
    vital_statistics_notes     TEXT,
    overall_impression         TEXT         NOT NULL,
    aroma                      TEXT         NOT NULL,
    appearance                 TEXT         NOT NULL,
    flavor                     TEXT         NOT NULL,
    mouthfeel                  TEXT         NOT NULL,
    comments                   TEXT         NOT NULL,
    history                    TEXT,
    characteristic_ingredients TEXT,
    style_comparison           TEXT,
    introduction               TEXT,
    entry_instructions         TEXT,
    glassware_id               SMALLINT     REFERENCES glassware (id),
    CHECK (alcohol_by_volume_min <= alcohol_by_volume_max),
    CHECK (og_min <= og_max),
    CHECK (fg_min <= fg_max),
    CHECK (bitterness_min <= bitterness_max),
    CHECK (color_min <= color_max)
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

CREATE INDEX style_category_id_idx ON style (category_id);
CREATE INDEX style_bjcp_id_idx     ON style (bjcp_id);
CREATE INDEX style_glassware_id_idx ON style (glassware_id);
CREATE INDEX style_tags_tag_id_idx ON style_tags (tag_id);

COMMENT ON COLUMN style.slug                   IS 'Stable unique identifier, independent of id';
COMMENT ON COLUMN style.bjcp_id                IS 'BJCP 2015 style code; shared by sub-styles (07C, 21B, 27A)';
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
COMMENT ON COLUMN style.vital_statistics_notes IS 'Guidance when the vital statistics are not given as ranges';
COMMENT ON COLUMN style.introduction           IS 'Introductory paragraph that precedes the style description in the BJCP guidelines';
COMMENT ON COLUMN style.entry_instructions     IS 'What a competition entrant must specify; sub-styles of 07C, 21B and 27A inherit it from their parent';
COMMENT ON COLUMN style.glassware_id           IS 'Recommended glass; NULL for styles the glassware guide does not mention';

INSERT INTO style_category (id, name) VALUES
    (1, 'Standard American Beer'),
    (2, 'International Lager'),
    (3, 'Czech Lager'),
    (4, 'Pale Malty European Lager'),
    (5, 'Pale Bitter European Beer'),
    (6, 'Amber Malty European Lager'),
    (7, 'Amber Bitter European Beer'),
    (8, 'Dark European Lager'),
    (9, 'Strong European Beer'),
    (10, 'German Wheat Beer'),
    (11, 'British Bitter'),
    (12, 'Pale Commonwealth Beer'),
    (13, 'Brown British Beer'),
    (14, 'Scottish Ale'),
    (15, 'Irish Beer'),
    (16, 'Dark British Beer'),
    (17, 'Strong British Ale'),
    (18, 'Pale American Ale'),
    (19, 'Amber and Brown American Beer'),
    (20, 'American Porter and Stout'),
    (21, 'IPA'),
    (22, 'Strong American Ale'),
    (23, 'European Sour Ale'),
    (24, 'Belgian Ale'),
    (25, 'Strong Belgian Ale'),
    (26, 'Trappist Ale'),
    (27, 'Historical Beer'),
    (28, 'American Wild Ale'),
    (29, 'Fruit Beer'),
    (30, 'Spiced Beer'),
    (31, 'Alternative Fermentables Beer'),
    (32, 'Smoked Beer'),
    (33, 'Wood Beer'),
    (34, 'Specialty Beer');

INSERT INTO glassware (id, slug, name) VALUES
    (1, 'tumbler', 'Tumbler'),
    (2, 'pint', 'Pint'),
    (3, 'chalice', 'Chalice'),
    (4, 'shaker', 'Shaker'),
    (5, 'snifter', 'Snifter'),
    (6, 'mug', 'Mug'),
    (7, 'flute', 'Flute'),
    (8, 'stange', 'Stange'),
    (9, 'pilsner', 'Pilsner'),
    (10, 'tulip', 'Tulip'),
    (11, 'weizen', 'Weizen'),
    (12, 'ipa-glass', 'IPA Glass');

INSERT INTO style_tag (id, name) VALUES
    (1, 'aged'),
    (2, 'amber-ale-family'),
    (3, 'amber-color'),
    (4, 'amber-lager-family'),
    (5, 'any-fermentation'),
    (6, 'balanced'),
    (7, 'bitter'),
    (8, 'bock-family'),
    (9, 'bottom-fermented'),
    (10, 'british-isles'),
    (11, 'brown-ale-family'),
    (12, 'central-europe'),
    (13, 'craft-style'),
    (14, 'dark-color'),
    (15, 'dark-lager-family'),
    (16, 'eastern-europe'),
    (17, 'fruit'),
    (18, 'high-strength'),
    (19, 'historical-style'),
    (20, 'hoppy'),
    (21, 'ipa-family'),
    (22, 'lagered'),
    (23, 'malty'),
    (24, 'north-america'),
    (25, 'pacific'),
    (26, 'pale-ale-family'),
    (27, 'pale-color'),
    (28, 'pale-lager-family'),
    (29, 'pilsner-family'),
    (30, 'porter-family'),
    (31, 'roasty'),
    (32, 'session-strength'),
    (33, 'smoke'),
    (34, 'sour'),
    (35, 'sour-ale-family'),
    (36, 'specialty-beer'),
    (37, 'specialty-family'),
    (38, 'spice'),
    (39, 'standard-strength'),
    (40, 'stout-family'),
    (41, 'strong-ale-family'),
    (42, 'sweet'),
    (43, 'top-fermented'),
    (44, 'traditional-style'),
    (45, 'very-high-strength'),
    (46, 'western-europe'),
    (47, 'wheat-beer-family'),
    (48, 'wild-fermented'),
    (49, 'wood');

COMMIT;
