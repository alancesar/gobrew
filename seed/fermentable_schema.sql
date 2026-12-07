-- Fermentable catalog schema (PostgreSQL).
--
-- Column names follow gobrew/pkg/catalog.Fermentable. From Brewer's Friend
-- (seed/fermentable_pages.csv):
--   "Fermentable" -> name (link -> slug)
--   "Category"    -> category_id (fermentable_category)
--   "Type"        -> type_id (fermentable_type)
--   "Country"     -> country (ISO 3166-1 alpha-3, NULL when unknown)
--   "Color"       -> color (malt rating in °L)
--   "PPG"         -> ppg (gravity points per pound per US gallon)

BEGIN;

CREATE TABLE fermentable_category (
    id   SMALLINT PRIMARY KEY,
    name TEXT     NOT NULL UNIQUE
);

CREATE TABLE fermentable_type (
    id   SMALLINT PRIMARY KEY,
    name TEXT     NOT NULL UNIQUE
);

CREATE TABLE fermentable (
    id          BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug        TEXT         NOT NULL UNIQUE
                             CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name        TEXT         NOT NULL,
    category_id SMALLINT     NOT NULL REFERENCES fermentable_category (id),
    type_id     SMALLINT     NOT NULL REFERENCES fermentable_type (id),
    country     CHAR(3)      CHECK (country ~ '^[A-Z]{3}$'),
    color       SMALLINT     NOT NULL CHECK (color >= 0),
    ppg         NUMERIC(5,2) NOT NULL CHECK (ppg >= 0)
);

CREATE INDEX fermentable_category_id_idx ON fermentable (category_id);
CREATE INDEX fermentable_type_id_idx     ON fermentable (type_id);

COMMENT ON COLUMN fermentable.slug    IS 'Stable unique identifier, independent of id';
COMMENT ON COLUMN fermentable.country IS 'Country of origin, ISO 3166-1 alpha-3';
COMMENT ON COLUMN fermentable.color   IS 'Malt color rating in degrees Lovibond';
COMMENT ON COLUMN fermentable.ppg     IS 'Gravity points per pound per US gallon';

INSERT INTO fermentable_category (id, name) VALUES
    (1, 'Adjunct'),
    (2, 'Dry Extract'),
    (3, 'Fruit'),
    (4, 'Grain'),
    (5, 'Liquid Extract'),
    (6, 'Sugar');

INSERT INTO fermentable_type (id, name) VALUES
    (1, 'Acidulated malt'),
    (2, 'Base malt'),
    (3, 'Crystal malt'),
    (4, 'Extract'),
    (5, 'Fruit'),
    (6, 'Gluten-free malt'),
    (7, 'Honey'),
    (8, 'Juice'),
    (9, 'Other'),
    (10, 'Puree'),
    (11, 'Raw'),
    (12, 'Roasted malt'),
    (13, 'Smoked malt'),
    (14, 'Specialty malt'),
    (15, 'Sugar');

COMMIT;
