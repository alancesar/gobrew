-- Batch logbook schema (PostgreSQL).
--
-- Depends on batch_schema.sql.
--
-- What was recorded for a batch, read as a whole into gobrew/pkg/batch.Log.
-- Every row belongs to a batch and goes with it. The comparisons with the
-- recipe (planned vs. actual, efficiency) are derived by batch.NewReport,
-- never stored.
--
-- batch_step -> batch.StepLog, one row per brew-day step started:
--   stage        -> Stage (preparation, milling, mash, lautering, boil,
--                   chilling, pitching)
--   started_at   -> StartedAt
--   completed_at -> CompletedAt; NULL while the step is not completed
--
-- batch_hop_addition -> batch.HopAddition, one row per boil hop added:
--   hop_index -> Hop, the index of the hop in the recipe (recipe_hop.position
--                minus 1) of the version the batch brews
--   added_at  -> AddedAt
--
-- batch_measurement -> batch.Measurement; the fermentation readings are the
-- measurements of the fermentation stage with a gravity:
--   stage         -> Stage, a brew-day step or fermentation, maturation,
--                    conditioning
--   taken_at      -> TakenAt
--   point         -> Point (pre_boil, post_boil, original, fermenter, final),
--                    at most one per batch; NULL for a plain measurement
--   description   -> Description
--   volume_l      -> Volume, in liters
--   temperature_c -> Temperature, in °C
--   ph            -> PH
--   gravity       -> Gravity, in the unit of gravity_unit: 'sg' for a
--                    hydrometer, 'brix' for a refractometer
-- A NULL value means not measured.

BEGIN;

CREATE TABLE batch_step (
    batch_id     BIGINT      NOT NULL REFERENCES batch (id) ON DELETE CASCADE,
    stage        TEXT        NOT NULL
                 CHECK (stage IN ('preparation', 'milling', 'mash', 'lautering', 'boil', 'chilling', 'pitching')),
    started_at   TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ CHECK (completed_at >= started_at),
    PRIMARY KEY (batch_id, stage)
);

CREATE TABLE batch_hop_addition (
    batch_id  BIGINT      NOT NULL REFERENCES batch (id) ON DELETE CASCADE,
    hop_index SMALLINT    NOT NULL CHECK (hop_index >= 0),
    added_at  TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (batch_id, hop_index)
);

CREATE TABLE batch_measurement (
    id            BIGINT           GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    batch_id      BIGINT           NOT NULL REFERENCES batch (id) ON DELETE CASCADE,
    stage         TEXT             NOT NULL
                  CHECK (stage IN ('preparation', 'milling', 'mash', 'lautering', 'boil', 'chilling', 'pitching',
                                   'fermentation', 'maturation', 'conditioning')),
    taken_at      TIMESTAMPTZ      NOT NULL,
    point         TEXT             CHECK (point IN ('pre_boil', 'post_boil', 'original', 'fermenter', 'final')),
    description   TEXT             NOT NULL DEFAULT '',
    volume_l      DOUBLE PRECISION CHECK (volume_l > 0),
    temperature_c DOUBLE PRECISION,
    ph            DOUBLE PRECISION CHECK (ph > 0 AND ph <= 14),
    gravity       DOUBLE PRECISION CHECK (gravity > 0),
    gravity_unit  TEXT             CHECK (gravity_unit IN ('sg', 'brix')),
    CHECK ((gravity IS NULL) = (gravity_unit IS NULL))
);

CREATE UNIQUE INDEX batch_measurement_point ON batch_measurement (batch_id, point) WHERE point IS NOT NULL;
CREATE INDEX batch_measurement_batch ON batch_measurement (batch_id, taken_at);

COMMENT ON COLUMN batch_hop_addition.hop_index IS 'Index of the hop in the recipe the batch brews, from 0';
COMMENT ON COLUMN batch_measurement.point      IS 'Planned value the measurement stands for; at most one per batch';
COMMENT ON COLUMN batch_measurement.gravity    IS 'Reading in gravity_unit: SG from a hydrometer, Brix from a refractometer';

COMMIT;
