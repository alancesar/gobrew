-- Equipment profile schema (PostgreSQL).
--
-- Column names follow gobrew/pkg/recipe/equipment.Profile:
--   batch_size_l / pre_boil_volume_l / post_boil_volume_l
--                     -> BatchSize / PreBoilVolume / PostBoilVolume (volume.Volume),
--                        stored in liters; post_boil_volume_l NULL means the batch size
--   efficiency        -> Efficiency, brewhouse efficiency into the kettle, as a
--                        decimal fraction: 0.72 means 72%
--   boil_time_min     -> BoilTime, in minutes
--   bitterness_method -> BitternessMethod (hop.Method)
--   elevation_m       -> ElevationInMeters

BEGIN;

CREATE TABLE equipment_profile (
    id                 BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name               TEXT         NOT NULL,
    batch_size_l       NUMERIC(7,3) NOT NULL CHECK (batch_size_l > 0),
    pre_boil_volume_l  NUMERIC(7,3) NOT NULL CHECK (pre_boil_volume_l > 0),
    post_boil_volume_l NUMERIC(7,3)          CHECK (post_boil_volume_l > 0),
    efficiency         NUMERIC(4,3) NOT NULL CHECK (efficiency > 0 AND efficiency <= 1),
    boil_time_min      SMALLINT     NOT NULL CHECK (boil_time_min > 0),
    bitterness_method  TEXT         NOT NULL
                       CHECK (bitterness_method IN ('tinseth', 'rager', 'daniels', 'garetz')),
    elevation_m        NUMERIC(6,1) NOT NULL DEFAULT 0
);

COMMENT ON COLUMN equipment_profile.batch_size_l       IS 'Volume in the fermenter, in liters';
COMMENT ON COLUMN equipment_profile.pre_boil_volume_l  IS 'Wort collected before the boil, in liters';
COMMENT ON COLUMN equipment_profile.post_boil_volume_l IS 'Volume in the kettle at the end of the boil, in liters; NULL means the batch size';
COMMENT ON COLUMN equipment_profile.efficiency         IS 'Brewhouse efficiency into the kettle, as a decimal fraction (0.72 = 72%)';
COMMENT ON COLUMN equipment_profile.boil_time_min      IS 'Boil length, in minutes';
COMMENT ON COLUMN equipment_profile.bitterness_method  IS 'IBU formula (hop.Method)';
COMMENT ON COLUMN equipment_profile.elevation_m        IS 'Brewery elevation above sea level, in meters; used by Garetz';

COMMIT;
