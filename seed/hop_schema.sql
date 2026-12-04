-- Hop catalog schema (PostgreSQL).
--
-- Column names follow gobrew/pkg/recipe/hop.Hop:
--   JSON "alpha_acid_composition" -> alpha_acids_min / alpha_acids_max (Hop.AlphaAcids,
--                                    decimal fraction: 0.125 means 12.5%)
--   JSON "beta_acid_composition"  -> beta_acids_min / beta_acids_max (same unit)
--   JSON "purpose"                -> hop_purposes (N:N with hop_purpose)
--   JSON "characteristics"        -> hop_characteristics (N:N with hop_characteristic),
--                                    a controlled vocabulary extracted from the free text
--   "substitutes" from beer-database/mongo-seed/hops.json
--                                 -> hop_substitutes (N:N of hop with itself)
--
-- A single value such as "4.5%" becomes min = max. Hops without data keep NULL.

BEGIN;

CREATE TABLE hop_purpose (
    id   SMALLINT PRIMARY KEY,
    name TEXT     NOT NULL UNIQUE
);

CREATE TABLE hop_characteristic (
    id   SMALLINT PRIMARY KEY,
    name TEXT     NOT NULL UNIQUE
);

CREATE TABLE hop (
    id              BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug            TEXT         NOT NULL UNIQUE
                                 CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name            TEXT         NOT NULL,
    country         CHAR(3)      CHECK (country ~ '^[A-Z]{3}$'),
    alpha_acids_min NUMERIC(5,4) CHECK (alpha_acids_min BETWEEN 0 AND 1),
    alpha_acids_max NUMERIC(5,4) CHECK (alpha_acids_max BETWEEN 0 AND 1),
    beta_acids_min  NUMERIC(5,4) CHECK (beta_acids_min BETWEEN 0 AND 1),
    beta_acids_max  NUMERIC(5,4) CHECK (beta_acids_max BETWEEN 0 AND 1),
    description     TEXT         NOT NULL,
    CHECK (alpha_acids_min <= alpha_acids_max),
    CHECK (beta_acids_min <= beta_acids_max)
);

CREATE TABLE hop_purposes (
    hop_id     BIGINT   NOT NULL REFERENCES hop (id) ON DELETE CASCADE,
    purpose_id SMALLINT NOT NULL REFERENCES hop_purpose (id),
    PRIMARY KEY (hop_id, purpose_id)
);

CREATE TABLE hop_characteristics (
    hop_id            BIGINT   NOT NULL REFERENCES hop (id) ON DELETE CASCADE,
    characteristic_id SMALLINT NOT NULL REFERENCES hop_characteristic (id),
    PRIMARY KEY (hop_id, characteristic_id)
);

CREATE TABLE hop_substitutes (
    hop_id        BIGINT NOT NULL REFERENCES hop (id) ON DELETE CASCADE,
    substitute_id BIGINT NOT NULL REFERENCES hop (id) ON DELETE CASCADE,
    PRIMARY KEY (hop_id, substitute_id),
    CHECK (hop_id <> substitute_id)
);

CREATE INDEX hop_purposes_purpose_id_idx               ON hop_purposes (purpose_id);
CREATE INDEX hop_characteristics_characteristic_id_idx ON hop_characteristics (characteristic_id);
CREATE INDEX hop_substitutes_substitute_id_idx         ON hop_substitutes (substitute_id);

COMMENT ON TABLE hop_substitutes IS 'Hops that can replace hop_id in a recipe. Directional: B listed as a substitute for A does not make A a substitute for B';

COMMENT ON COLUMN hop.slug            IS 'Stable unique identifier, independent of id';
COMMENT ON COLUMN hop.country         IS 'Country of origin, ISO 3166-1 alpha-3';
COMMENT ON COLUMN hop.alpha_acids_min IS 'Lowest alpha acid content, as a decimal fraction (0.125 = 12.5%)';
COMMENT ON COLUMN hop.alpha_acids_max IS 'Highest alpha acid content, as a decimal fraction (0.125 = 12.5%)';
COMMENT ON COLUMN hop.beta_acids_min  IS 'Lowest beta acid content, as a decimal fraction';
COMMENT ON COLUMN hop.beta_acids_max  IS 'Highest beta acid content, as a decimal fraction';

INSERT INTO hop_purpose (id, name) VALUES
    (1, 'Aroma'),
    (2, 'Bittering');

INSERT INTO hop_characteristic (id, name) VALUES
    (1, 'Berry'),
    (2, 'Citrus'),
    (3, 'Clean'),
    (4, 'Continental'),
    (5, 'Earthy'),
    (6, 'English'),
    (7, 'Floral'),
    (8, 'Fruity'),
    (9, 'Grapefruit'),
    (10, 'Grassy'),
    (11, 'Herbal'),
    (12, 'Lemon'),
    (13, 'Lime'),
    (14, 'Melon'),
    (15, 'Mint'),
    (16, 'Neutral'),
    (17, 'Noble'),
    (18, 'Orange'),
    (19, 'Pepper'),
    (20, 'Pine'),
    (21, 'Resinous'),
    (22, 'Spicy'),
    (23, 'Stone Fruit'),
    (24, 'Sweet'),
    (25, 'Tropical Fruit'),
    (26, 'Woody');

COMMIT;
