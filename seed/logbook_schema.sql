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
-- batch_misc_addition -> batch.MiscAddition, one row per boil misc added:
--   misc_index -> Misc, the index of the misc in the recipe (recipe_misc.position
--                 minus 1) of the version the batch brews
--   added_at   -> AddedAt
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
--
-- batch_event -> batch.Event, planned or done over a range of days:
--   kind          -> Kind (pitch, krausen, dry_hop, diacetyl_rest, cold_crash),
--                    at most one pitch per batch
--   start_day     -> StartDay, the planned day Dn from the brew day
--   end_day       -> EndDay, the planned last day, included
--   started_at    -> StartedAt; NULL while not started
--   ended_at      -> EndedAt; NULL while not ended
--   description   -> Description
--   temperature_c -> Temperature, the target in °C; NULL for none
--   hop_index     -> Hop, the index of the dry hop in the recipe the batch
--                    brews (as batch_hop_addition); dry_hop only, at most one
--                    event per hop
--   yeast_g       -> Quantity, the yeast pitched in grams; pitch only, NULL
--                    when not given
--   generation    -> Generation; pitch only, NULL when not given
--   hydrated      -> Hydrated; pitch only
--
-- batch_maturation -> batch.Maturation, at most one row per batch:
--   vessel        -> Vessel (primary, secondary, barrel); NULL when not given
--   barrel        -> Barrel; barrel only, empty when not given
--   started_on    -> StartedOn, day maturation or racking began; NULL when not
--                    started
--   days          -> Days, target duration in days; NULL when not given
--   temperature_c -> Temperature, target or cellar temperature in °C; NULL
--                    when not given
--   ended_on      -> EndedOn, explicit completion date; NULL when not ended
--   notes         -> Notes; empty when not given
--
-- batch_maturation_addition -> batch.MaturationAddition, ingredients added
-- during maturation (fruit, coffee, vanilla, oak):
--   misc_index -> Misc, optional index of a secondary misc in the recipe the
--                 batch brews (from 0); NULL for an ad-hoc addition
--   name       -> Name; required when misc_index is NULL
--   amount     -> Amount, in unit; NULL when omitted (paired with unit)
--   unit       -> Unit (g, ml, item); NULL when omitted (paired with amount)
--   added_at   -> AddedAt
--   removed_at -> RemovedAt; NULL while still in or not removed
--   notes      -> Notes; empty when not given
--
-- batch_incident -> batch.Incident, something that went wrong:
--   stage       -> Stage, as batch_measurement
--   occurred_at -> OccurredAt
--   title       -> Title
--   description -> Description
--   severity    -> Severity (low, medium, high)
--
-- batch_incident_photo -> batch.Photo, a picture of an incident; the file is
-- in the object storage, uploaded by the app with a presigned URL, and the row
-- is stored once it is there:
--   object_key   -> Key, the name of the object
--                   (batches/{batch}/incidents/{incident}/{random}{ext})
--   content_type -> ContentType, an image type
--   uploaded_at  -> UploadedAt
--
-- batch_carbonation -> batch.Carbonation, at most one row per batch:
--   method         -> Method (forced, priming)
--   pressure_bar   -> Pressure, in bar; forced only
--   temperature_c  -> Temperature, in °C; beer temperature for forced,
--                     optional highest fermentation temperature for priming
--   elevation_m    -> Elevation, in meters; optional override for forced
--   target_volumes -> TargetVolumes, in vol CO₂; priming only
--   sugar          -> Sugar (sucrose, dextrose); priming only
--   volume_l       -> Volume, in liters; optional override for priming
--   days           -> Days; NULL when not given
--
-- batch_packaging -> batch.Packaging, at most one row per batch (the
-- packaging date lives on batch.packaged_on):
--   keg_volume_l  -> KegVolume, in liters; NULL when none
--   bottle_count  -> BottleCount; NULL when none (paired with bottle_size_l)
--   bottle_size_l -> BottleSize, in liters; NULL when none
--   losses_l      -> Losses, in liters; NULL falls back in the report to
--                    fermenter volume minus packaged volume
--   label         -> Label; empty when not given
--
-- batch_conditioning -> batch.Conditioning, at most one row per batch (the
-- start date lives on batch.packaged_on):
--   days          -> Days, target duration in days; NULL falls back in the
--                    report to batch_carbonation.days
--   temperature_c -> Temperature, in °C; NULL falls back in the report to
--                    batch_carbonation.temperature_c for forced carbonation
--   ended_on      -> EndedOn, explicit completion date; NULL when not ended
--   notes         -> Notes; empty when not given
--
-- batch_tasting -> batch.Tasting, at most one row per batch:
--   tasted_on   -> TastedOn, tasting date; NULL falls back in the report to
--                  batch.completed_on
--   appearance  -> Appearance, score in [0, 5]; NULL when not scored
--   aroma       -> Aroma, score in [0, 5]; NULL when not scored
--   flavor      -> Flavor, score in [0, 5]; NULL when not scored
--   body        -> Body, score in [0, 5]; NULL when not scored
--   carbonation -> Carbonation, score in [0, 5]; NULL when not scored
--   overall     -> Overall, explicit score in [0, 5]; NULL falls back in the
--                  report to the arithmetic mean of the scored criteria
--   impressions -> Impressions; empty when not given
--   next_time   -> NextTime; empty when not given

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

CREATE TABLE batch_misc_addition (
    batch_id   BIGINT      NOT NULL REFERENCES batch (id) ON DELETE CASCADE,
    misc_index SMALLINT    NOT NULL CHECK (misc_index >= 0),
    added_at   TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (batch_id, misc_index)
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

CREATE TABLE batch_event (
    id            BIGINT           GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    batch_id      BIGINT           NOT NULL REFERENCES batch (id) ON DELETE CASCADE,
    kind          TEXT             NOT NULL
                  CHECK (kind IN ('pitch', 'krausen', 'dry_hop', 'diacetyl_rest', 'cold_crash')),
    start_day     SMALLINT         NOT NULL CHECK (start_day >= 0),
    end_day       SMALLINT         NOT NULL CHECK (end_day >= start_day),
    started_at    TIMESTAMPTZ,
    ended_at      TIMESTAMPTZ      CHECK (ended_at IS NULL OR (started_at IS NOT NULL AND ended_at >= started_at)),
    description   TEXT             NOT NULL DEFAULT '',
    temperature_c DOUBLE PRECISION,
    hop_index     SMALLINT         CHECK (hop_index >= 0),
    yeast_g       DOUBLE PRECISION CHECK (yeast_g > 0),
    generation    SMALLINT         CHECK (generation > 0),
    hydrated      BOOLEAN          NOT NULL DEFAULT false,
    CHECK ((kind = 'dry_hop') = (hop_index IS NOT NULL)),
    CHECK (kind = 'pitch' OR (yeast_g IS NULL AND generation IS NULL AND NOT hydrated))
);

CREATE TABLE batch_maturation (
    batch_id      BIGINT           PRIMARY KEY REFERENCES batch (id) ON DELETE CASCADE,
    vessel        TEXT             CHECK (vessel IN ('primary', 'secondary', 'barrel')),
    barrel        TEXT             NOT NULL DEFAULT '',
    started_on    DATE,
    days          SMALLINT         CHECK (days > 0),
    temperature_c DOUBLE PRECISION,
    ended_on      DATE             CHECK (ended_on IS NULL OR (started_on IS NOT NULL AND ended_on >= started_on)),
    notes         TEXT             NOT NULL DEFAULT '',
    CHECK (vessel = 'barrel' OR btrim(barrel) = ''),
    CHECK (vessel IS NOT NULL OR started_on IS NOT NULL OR days IS NOT NULL
        OR temperature_c IS NOT NULL OR ended_on IS NOT NULL OR btrim(notes) <> '')
);

CREATE TABLE batch_maturation_addition (
    id         BIGINT           GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    batch_id   BIGINT           NOT NULL REFERENCES batch (id) ON DELETE CASCADE,
    misc_index SMALLINT         CHECK (misc_index >= 0),
    name       TEXT             NOT NULL DEFAULT '',
    amount     DOUBLE PRECISION CHECK (amount > 0),
    unit       TEXT             CHECK (unit IN ('g', 'ml', 'item')),
    added_at   TIMESTAMPTZ      NOT NULL,
    removed_at TIMESTAMPTZ      CHECK (removed_at IS NULL OR removed_at >= added_at),
    notes      TEXT             NOT NULL DEFAULT '',
    CHECK (misc_index IS NOT NULL OR btrim(name) <> ''),
    CHECK ((amount IS NULL) = (unit IS NULL))
);

CREATE TABLE batch_incident (
    id          BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    batch_id    BIGINT      NOT NULL REFERENCES batch (id) ON DELETE CASCADE,
    stage       TEXT        NOT NULL
                CHECK (stage IN ('preparation', 'milling', 'mash', 'lautering', 'boil', 'chilling', 'pitching',
                                 'fermentation', 'maturation', 'conditioning')),
    occurred_at TIMESTAMPTZ NOT NULL,
    title       TEXT        NOT NULL CHECK (title <> ''),
    description TEXT        NOT NULL DEFAULT '',
    severity    TEXT        NOT NULL CHECK (severity IN ('low', 'medium', 'high'))
);

CREATE TABLE batch_incident_photo (
    id           BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    incident_id  BIGINT      NOT NULL REFERENCES batch_incident (id) ON DELETE CASCADE,
    object_key   TEXT        NOT NULL UNIQUE,
    content_type TEXT        NOT NULL,
    uploaded_at  TIMESTAMPTZ NOT NULL
);

CREATE TABLE batch_carbonation (
    batch_id       BIGINT           PRIMARY KEY REFERENCES batch (id) ON DELETE CASCADE,
    method         TEXT             NOT NULL CHECK (method IN ('forced', 'priming')),
    pressure_bar   DOUBLE PRECISION CHECK (pressure_bar >= 0),
    temperature_c  DOUBLE PRECISION,
    elevation_m    DOUBLE PRECISION,
    target_volumes DOUBLE PRECISION CHECK (target_volumes > 0),
    sugar          TEXT             CHECK (sugar IN ('sucrose', 'dextrose')),
    volume_l       DOUBLE PRECISION CHECK (volume_l > 0),
    days           SMALLINT         CHECK (days > 0),
    CHECK (
        (method = 'forced'
            AND pressure_bar IS NOT NULL
            AND temperature_c IS NOT NULL
            AND target_volumes IS NULL
            AND sugar IS NULL
            AND volume_l IS NULL)
        OR
        (method = 'priming'
            AND target_volumes IS NOT NULL
            AND sugar IS NOT NULL
            AND pressure_bar IS NULL
            AND elevation_m IS NULL)
    )
);

CREATE TABLE batch_packaging (
    batch_id      BIGINT           PRIMARY KEY REFERENCES batch (id) ON DELETE CASCADE,
    keg_volume_l  DOUBLE PRECISION CHECK (keg_volume_l > 0),
    bottle_count  INTEGER          CHECK (bottle_count > 0),
    bottle_size_l DOUBLE PRECISION CHECK (bottle_size_l > 0),
    losses_l      DOUBLE PRECISION CHECK (losses_l >= 0),
    label         TEXT             NOT NULL DEFAULT '',
    CHECK ((bottle_count IS NULL) = (bottle_size_l IS NULL)),
    CHECK (keg_volume_l IS NOT NULL OR bottle_count IS NOT NULL OR losses_l IS NOT NULL OR btrim(label) <> '')
);

CREATE TABLE batch_conditioning (
    batch_id      BIGINT           PRIMARY KEY REFERENCES batch (id) ON DELETE CASCADE,
    days          SMALLINT         CHECK (days > 0),
    temperature_c DOUBLE PRECISION,
    ended_on      DATE,
    notes         TEXT             NOT NULL DEFAULT '',
    CHECK (days IS NOT NULL OR temperature_c IS NOT NULL OR ended_on IS NOT NULL OR btrim(notes) <> '')
);

CREATE TABLE batch_tasting (
    batch_id    BIGINT           PRIMARY KEY REFERENCES batch (id) ON DELETE CASCADE,
    tasted_on   DATE,
    appearance  DOUBLE PRECISION CHECK (appearance >= 0 AND appearance <= 5),
    aroma       DOUBLE PRECISION CHECK (aroma >= 0 AND aroma <= 5),
    flavor      DOUBLE PRECISION CHECK (flavor >= 0 AND flavor <= 5),
    body        DOUBLE PRECISION CHECK (body >= 0 AND body <= 5),
    carbonation DOUBLE PRECISION CHECK (carbonation >= 0 AND carbonation <= 5),
    overall     DOUBLE PRECISION CHECK (overall >= 0 AND overall <= 5),
    impressions TEXT             NOT NULL DEFAULT '',
    next_time   TEXT             NOT NULL DEFAULT '',
    CHECK (tasted_on IS NOT NULL
        OR appearance IS NOT NULL
        OR aroma IS NOT NULL
        OR flavor IS NOT NULL
        OR body IS NOT NULL
        OR carbonation IS NOT NULL
        OR overall IS NOT NULL
        OR btrim(impressions) <> ''
        OR btrim(next_time) <> '')
);

CREATE UNIQUE INDEX batch_measurement_point ON batch_measurement (batch_id, point) WHERE point IS NOT NULL;
CREATE INDEX batch_measurement_batch ON batch_measurement (batch_id, taken_at);
CREATE UNIQUE INDEX batch_event_pitch ON batch_event (batch_id) WHERE kind = 'pitch';
CREATE UNIQUE INDEX batch_event_hop ON batch_event (batch_id, hop_index) WHERE hop_index IS NOT NULL;
CREATE INDEX batch_event_batch ON batch_event (batch_id, start_day);
CREATE INDEX batch_maturation_addition_batch ON batch_maturation_addition (batch_id, added_at);
CREATE INDEX batch_incident_batch ON batch_incident (batch_id, occurred_at);
CREATE INDEX batch_incident_photo_incident ON batch_incident_photo (incident_id, id);

COMMENT ON COLUMN batch_hop_addition.hop_index IS 'Index of the hop in the recipe the batch brews, from 0';
COMMENT ON COLUMN batch_measurement.point      IS 'Planned value the measurement stands for; at most one per batch';
COMMENT ON COLUMN batch_measurement.gravity    IS 'Reading in gravity_unit: SG from a hydrometer, Brix from a refractometer';
COMMENT ON COLUMN batch_event.start_day        IS 'Planned first day Dn, from the brew day (D0)';
COMMENT ON COLUMN batch_event.hop_index        IS 'Index of the dry hop in the recipe the batch brews, from 0';
COMMENT ON COLUMN batch_maturation.vessel      IS 'Maturation container: primary, secondary or barrel; NULL when not given';
COMMENT ON COLUMN batch_maturation.barrel      IS 'Wood barrel details (wood, toast, previous spirit or wine); barrel vessel only';
COMMENT ON COLUMN batch_maturation.started_on  IS 'Day maturation or racking started; NULL when not started';
COMMENT ON COLUMN batch_maturation.days        IS 'Target maturation duration in days; NULL when not given';
COMMENT ON COLUMN batch_maturation.temperature_c IS 'Target or cellar maturation temperature, in °C; NULL when not given';
COMMENT ON COLUMN batch_maturation.ended_on    IS 'Explicit maturation completion day; NULL when not explicitly ended';
COMMENT ON COLUMN batch_maturation.notes       IS 'Maturation notes; empty when not given';
COMMENT ON COLUMN batch_maturation_addition.misc_index IS 'Optional index of a secondary misc in the recipe the batch brews, from 0';
COMMENT ON COLUMN batch_maturation_addition.name       IS 'Ingredient added during maturation; required when misc_index is NULL';
COMMENT ON COLUMN batch_maturation_addition.amount     IS 'Quantity added, in unit; NULL when omitted';
COMMENT ON COLUMN batch_maturation_addition.unit       IS 'Unit of amount: g, ml or item; NULL when omitted';
COMMENT ON COLUMN batch_maturation_addition.removed_at IS 'When the addition was removed; NULL while still in or not removed';
COMMENT ON COLUMN batch_incident_photo.object_key IS 'Name of the photo in the object storage bucket';
COMMENT ON COLUMN batch_carbonation.pressure_bar   IS 'Regulator gauge pressure, in bar (forced carbonation only)';
COMMENT ON COLUMN batch_carbonation.temperature_c  IS 'Beer temperature for forced carbonation, or highest fermentation temperature for priming, in °C';
COMMENT ON COLUMN batch_carbonation.elevation_m    IS 'Elevation override for forced carbonation, in meters; NULL uses the recipe equipment elevation';
COMMENT ON COLUMN batch_carbonation.target_volumes IS 'Target dissolved CO₂, in volumes (priming only)';
COMMENT ON COLUMN batch_carbonation.sugar          IS 'Priming sugar: sucrose or dextrose (priming only)';
COMMENT ON COLUMN batch_carbonation.volume_l       IS 'Beer volume override for priming, in liters; NULL uses the fermenter measurement or recipe batch size';
COMMENT ON COLUMN batch_carbonation.days           IS 'Carbonation or conditioning duration in days; NULL when not given';
COMMENT ON COLUMN batch_packaging.keg_volume_l     IS 'Volume packaged in a keg, in liters; NULL when none';
COMMENT ON COLUMN batch_packaging.bottle_count     IS 'Number of bottles filled; NULL when none';
COMMENT ON COLUMN batch_packaging.bottle_size_l    IS 'Volume of each bottle, in liters; NULL when none';
COMMENT ON COLUMN batch_packaging.losses_l         IS 'Packaging losses, in liters; NULL falls back in the report to fermenter volume minus packaged volume';
COMMENT ON COLUMN batch_packaging.label            IS 'Batch label or code (e.g. PQ-07); empty when not given';
COMMENT ON COLUMN batch_conditioning.days          IS 'Target conditioning duration in days; NULL falls back in the report to batch_carbonation.days';
COMMENT ON COLUMN batch_conditioning.temperature_c IS 'Conditioning temperature, in °C; NULL falls back in the report to forced carbonation temperature';
COMMENT ON COLUMN batch_conditioning.ended_on      IS 'Explicit conditioning completion day; NULL when not explicitly ended';
COMMENT ON COLUMN batch_conditioning.notes         IS 'Conditioning notes; empty when not given';
COMMENT ON COLUMN batch_tasting.tasted_on          IS 'Day the batch was tasted; NULL falls back in the report to batch.completed_on';
COMMENT ON COLUMN batch_tasting.appearance         IS 'Appearance score in [0, 5]; NULL when not scored';
COMMENT ON COLUMN batch_tasting.aroma              IS 'Aroma score in [0, 5]; NULL when not scored';
COMMENT ON COLUMN batch_tasting.flavor             IS 'Flavor score in [0, 5]; NULL when not scored';
COMMENT ON COLUMN batch_tasting.body               IS 'Body / mouthfeel score in [0, 5]; NULL when not scored';
COMMENT ON COLUMN batch_tasting.carbonation        IS 'Carbonation score in [0, 5]; NULL when not scored';
COMMENT ON COLUMN batch_tasting.overall            IS 'Explicit overall score in [0, 5]; NULL falls back in the report to the mean of scored criteria';
COMMENT ON COLUMN batch_tasting.impressions        IS 'Sensory tasting impressions; empty when not given';
COMMENT ON COLUMN batch_tasting.next_time          IS 'Adjustments for the next brew; empty when not given';

COMMIT;
