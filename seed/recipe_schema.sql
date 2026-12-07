-- Recipe schema (PostgreSQL).
--
-- Depends on style_schema.sql, fermentable_schema.sql, hop_schema.sql,
-- yeast_schema.sql and equipment_schema.sql.
--
-- Column names follow gobrew/pkg/recipe.Recipe and its ingredient types:
--   recipe                  -> Recipe; the equipment columns are the recipe's own copy of
--                              equipment.Profile (see equipment_schema.sql), and
--                              equipment_profile_id is the profile it came from
--   recipe_fermentable      -> Recipe.Fermentables (recipe.Fermentable)
--   recipe_hop              -> Recipe.Hops (recipe.Hop)
--   recipe_misc             -> Recipe.Misc (recipe.Misc): finings, water agents,
--                              nutrients, spices; no catalog, always the recipe's own
--   recipe_yeast            -> Recipe.Yeast (recipe.Yeast)
--
-- Fermentables carry the maltster and the country of origin, hops only the
-- country: the hop is identified by its variety, and what varies by supplier
-- (alpha acids of the lot) is already a column.
--
-- Ingredients keep their own name and values, so editing the recipe or the
-- catalog does not change the other; fermentable_id, hop_id and yeast_id point to the
-- catalog entry they came from, if any (the Go code refers to it by its
-- slug). position keeps the order of the list. Updating a recipe replaces
-- its ingredient rows; deleting it removes them.
--
-- A recipe used by a batch is not changed or deleted: an update stores it as
-- a new version, a recipe row of its own with its own ingredients. origin_id
-- points to the first version (NULL in the first version itself) and version
-- counts from 1 within it; batches keep pointing to the version they brewed.
-- Volumes are in liters, masses in grams, temperatures in °C, fractions are
-- decimal (0.055 means 5.5%).

BEGIN;

CREATE TABLE recipe (
    id                   BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    origin_id            BIGINT       REFERENCES recipe (id) ON DELETE RESTRICT,
    version              INTEGER      NOT NULL DEFAULT 1 CHECK (version > 0),
    name                 TEXT         NOT NULL CHECK (name <> ''),
    style_id             BIGINT       REFERENCES style (id),
    equipment_profile_id BIGINT       REFERENCES equipment_profile (id) ON DELETE SET NULL,
    batch_size_l         NUMERIC(7,3) NOT NULL CHECK (batch_size_l > 0),
    pre_boil_volume_l    NUMERIC(7,3) NOT NULL CHECK (pre_boil_volume_l > 0),
    post_boil_volume_l   NUMERIC(7,3)          CHECK (post_boil_volume_l > 0),
    efficiency           NUMERIC(4,3) NOT NULL CHECK (efficiency > 0 AND efficiency <= 1),
    boil_time_min        SMALLINT     NOT NULL CHECK (boil_time_min > 0),
    bitterness_method    TEXT         NOT NULL
                         CHECK (bitterness_method IN ('tinseth', 'rager', 'daniels', 'garetz')),
    elevation_m          NUMERIC(6,1) NOT NULL DEFAULT 0,
    notes                TEXT         NOT NULL DEFAULT '',
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CHECK ((origin_id IS NULL) = (version = 1))
);

CREATE TABLE recipe_fermentable (
    recipe_id      BIGINT       NOT NULL REFERENCES recipe (id) ON DELETE CASCADE,
    position       SMALLINT     NOT NULL CHECK (position > 0),
    fermentable_id BIGINT       REFERENCES fermentable (id) ON DELETE SET NULL,
    name           TEXT         NOT NULL,
    category       TEXT         NOT NULL
                   CHECK (category IN ('Adjunct', 'Dry Extract', 'Fruit', 'Grain', 'Liquid Extract',
                                       'Sugar')),
    maltster       TEXT,
    country        CHAR(3)      CHECK (country ~ '^[A-Z]{3}$'),
    quantity_g     NUMERIC(9,2) NOT NULL CHECK (quantity_g > 0),
    color          NUMERIC(5,1) NOT NULL CHECK (color >= 0),
    ppg            NUMERIC(5,2) NOT NULL CHECK (ppg >= 0),
    late_addition  BOOLEAN      NOT NULL DEFAULT FALSE,
    PRIMARY KEY (recipe_id, position)
);

CREATE TABLE recipe_hop (
    recipe_id   BIGINT       NOT NULL REFERENCES recipe (id) ON DELETE CASCADE,
    position    SMALLINT     NOT NULL CHECK (position > 0),
    hop_id      BIGINT       REFERENCES hop (id) ON DELETE SET NULL,
    name        TEXT         NOT NULL,
    country     CHAR(3)      CHECK (country ~ '^[A-Z]{3}$'),
    quantity_g  NUMERIC(8,2) NOT NULL CHECK (quantity_g > 0),
    alpha_acids NUMERIC(5,4) NOT NULL CHECK (alpha_acids BETWEEN 0 AND 1),
    form        TEXT         NOT NULL CHECK (form IN ('pellet', 'whole')),
    application TEXT         NOT NULL CHECK (application IN ('boil', 'dry_hopping')),
    duration    SMALLINT     NOT NULL CHECK (duration >= 0),
    PRIMARY KEY (recipe_id, position)
);

CREATE TABLE recipe_misc (
    recipe_id BIGINT       NOT NULL REFERENCES recipe (id) ON DELETE CASCADE,
    position  SMALLINT     NOT NULL CHECK (position > 0),
    name      TEXT         NOT NULL CHECK (name <> ''),
    type      TEXT         NOT NULL
              CHECK (type IN ('spice', 'fining', 'water_agent', 'herb', 'flavor', 'other')),
    use       TEXT         NOT NULL CHECK (use IN ('mash', 'boil', 'primary', 'secondary', 'bottling')),
    amount    NUMERIC(9,2) NOT NULL CHECK (amount > 0),
    unit      TEXT         NOT NULL CHECK (unit IN ('g', 'ml', 'item')),
    duration  SMALLINT     NOT NULL CHECK (duration >= 0),
    notes     TEXT         NOT NULL DEFAULT '',
    PRIMARY KEY (recipe_id, position),
    CHECK (use <> 'bottling' OR duration = 0)
);

CREATE TABLE recipe_yeast (
    recipe_id         BIGINT       PRIMARY KEY REFERENCES recipe (id) ON DELETE CASCADE,
    yeast_id          BIGINT       REFERENCES yeast (id) ON DELETE SET NULL,
    name              TEXT         NOT NULL,
    laboratory        TEXT         NOT NULL,
    product           TEXT         NOT NULL,
    quantity_g        NUMERIC(7,2) CHECK (quantity_g >= 0),
    starter_volume_l  NUMERIC(6,3) CHECK (starter_volume_l > 0),
    form              TEXT         NOT NULL CHECK (form IN ('dry', 'liquid')),
    attenuation_min   NUMERIC(4,3) NOT NULL CHECK (attenuation_min >= 0 AND attenuation_min < 1),
    attenuation_max   NUMERIC(4,3) NOT NULL CHECK (attenuation_max >= 0 AND attenuation_max < 1),
    temperature_min_c NUMERIC(4,1) NOT NULL,
    temperature_max_c NUMERIC(4,1) NOT NULL,
    flocculation      TEXT         NOT NULL
                      CHECK (flocculation IN ('low', 'medium low', 'medium', 'medium high', 'high',
                                              'very high')),
    CHECK (attenuation_min <= attenuation_max),
    CHECK (temperature_min_c <= temperature_max_c)
);

CREATE UNIQUE INDEX recipe_origin_version_idx      ON recipe (COALESCE(origin_id, id), version);
CREATE INDEX recipe_style_id_idx                   ON recipe (style_id);
CREATE INDEX recipe_equipment_profile_id_idx       ON recipe (equipment_profile_id);
CREATE INDEX recipe_fermentable_fermentable_id_idx ON recipe_fermentable (fermentable_id);
CREATE INDEX recipe_hop_hop_id_idx                 ON recipe_hop (hop_id);
CREATE INDEX recipe_yeast_yeast_id_idx             ON recipe_yeast (yeast_id);

COMMENT ON COLUMN recipe.origin_id            IS 'First version of the recipe; NULL in the first version itself';
COMMENT ON COLUMN recipe.version              IS 'Version of the recipe, from 1; a version used by a batch is not changed';
COMMENT ON COLUMN recipe.style_id             IS 'Target style; NULL for a recipe without one';
COMMENT ON COLUMN recipe.equipment_profile_id IS 'Profile the batch values were copied from; changing them does not change the profile';
COMMENT ON COLUMN recipe.post_boil_volume_l   IS 'Volume in the kettle at the end of the boil, in liters; NULL means the batch size';
COMMENT ON COLUMN recipe.efficiency           IS 'Brewhouse efficiency into the kettle, as a decimal fraction (0.72 = 72%)';

COMMENT ON COLUMN recipe_fermentable.fermentable_id IS 'Catalog entry the ingredient came from; NULL for a custom one';
COMMENT ON COLUMN recipe_fermentable.maltster       IS 'Manufacturer; NULL when unknown';
COMMENT ON COLUMN recipe_fermentable.country        IS 'Country of origin, ISO 3166-1 alpha-3';
COMMENT ON COLUMN recipe_fermentable.color          IS 'Malt color rating in degrees Lovibond';
COMMENT ON COLUMN recipe_fermentable.ppg            IS 'Gravity points per pound per US gallon';
COMMENT ON COLUMN recipe_fermentable.category       IS 'Fermentable category (Grain and Adjunct go through the mash)';
COMMENT ON COLUMN recipe_fermentable.late_addition  IS 'Whether the ingredient is added during the boil, after the pre-boil reading';

COMMENT ON COLUMN recipe_hop.hop_id      IS 'Catalog entry the hop came from; NULL for a custom one';
COMMENT ON COLUMN recipe_hop.country     IS 'Country where the hop is grown, ISO 3166-1 alpha-3';
COMMENT ON COLUMN recipe_hop.alpha_acids IS 'Alpha acid content, as a decimal fraction (0.125 = 12.5%)';
COMMENT ON COLUMN recipe_hop.duration    IS 'Boil time in minutes for boil, contact time in days for dry_hopping';

COMMENT ON COLUMN recipe_misc.amount   IS 'Amount in unit: grams, milliliters or items (such as tablets)';
COMMENT ON COLUMN recipe_misc.duration IS 'Minutes for mash and boil (boil time left when added), days for primary and secondary, 0 for bottling';

COMMENT ON COLUMN recipe_yeast.yeast_id         IS 'Catalog entry the yeast came from; NULL for a custom one';
COMMENT ON COLUMN recipe_yeast.quantity_g       IS 'Total amount pitched, in grams; NULL when not given';
COMMENT ON COLUMN recipe_yeast.starter_volume_l IS 'Starter volume, in liters; NULL means no starter';
COMMENT ON COLUMN recipe_yeast.attenuation_min  IS 'Lowest apparent attenuation, as a decimal fraction';
COMMENT ON COLUMN recipe_yeast.attenuation_max  IS 'Highest apparent attenuation, as a decimal fraction';

COMMIT;
