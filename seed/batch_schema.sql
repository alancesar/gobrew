-- Batch schema (PostgreSQL).
--
-- Depends on recipe_schema.sql.
--
-- Column names follow gobrew/pkg/batch.Batch:
--   recipe_id    -> RecipeID, the recipe brewed
--   number       -> Number, counting the batches of the recipe from 1
--   planned_on   -> PlannedOn
--   brewed_on    -> BrewedOn, day 0 of the batch
--   packaged_on  -> PackagedOn
--   completed_on -> CompletedOn
--   notes        -> Notes
--   ingredients_bought   -> IngredientsBought
--   starter_ready        -> StarterReady
--   estimated_cost_cents -> EstimatedCost, in cents; NULL when not given
--   wort_correction      -> WortCorrection, the refractometer WCF; NULL when
--                           not given
--
-- The recipe is the plan (ingredients and estimates); the batch refers to it
-- and records what happened, so it keeps no copy of the recipe. A recipe with
-- batches cannot be deleted.
--
-- There is no status column: Batch.Status derives it from the dates (planned,
-- brew day, fermenting, conditioning, completed). A NULL date means not given.
--
-- The pre-brew checklist (Batch.Checklist) stores only what is marked by
-- hand: the ingredients bought, the starter ready and the estimated cost.
-- Whether the recipe is defined and the starter needed come from the recipe.

BEGIN;

CREATE TABLE batch (
    id           BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    recipe_id    BIGINT      NOT NULL REFERENCES recipe (id) ON DELETE RESTRICT,
    number       INTEGER     NOT NULL CHECK (number > 0),
    planned_on   DATE,
    brewed_on    DATE,
    packaged_on  DATE        CHECK (packaged_on >= brewed_on),
    completed_on DATE        CHECK (completed_on >= packaged_on),
    notes        TEXT        NOT NULL DEFAULT '',
    ingredients_bought   BOOLEAN NOT NULL DEFAULT false,
    starter_ready        BOOLEAN NOT NULL DEFAULT false,
    estimated_cost_cents BIGINT  CHECK (estimated_cost_cents > 0),
    wort_correction      DOUBLE PRECISION CHECK (wort_correction > 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (recipe_id, number),
    CHECK (packaged_on IS NULL OR brewed_on IS NOT NULL),
    CHECK (completed_on IS NULL OR packaged_on IS NOT NULL)
);

COMMENT ON COLUMN batch.number       IS 'Sequence of the batch within its recipe, from 1 (#07 is the seventh)';
COMMENT ON COLUMN batch.planned_on   IS 'Day the brew is planned for; NULL when not given';
COMMENT ON COLUMN batch.brewed_on    IS 'Brew day, day 0 of the batch; NULL while planned';
COMMENT ON COLUMN batch.packaged_on  IS 'Day the beer was kegged or bottled; NULL while fermenting';
COMMENT ON COLUMN batch.completed_on IS 'Day the batch was closed; NULL while conditioning';
COMMENT ON COLUMN batch.ingredients_bought   IS 'Pre-brew checklist: the ingredients were bought';
COMMENT ON COLUMN batch.starter_ready        IS 'Pre-brew checklist: the yeast starter is ready';
COMMENT ON COLUMN batch.estimated_cost_cents IS 'Estimated cost of the batch in cents; NULL when not given';
COMMENT ON COLUMN batch.wort_correction      IS 'Wort correction factor (WCF) of the refractometer; NULL when not given';

COMMIT;
