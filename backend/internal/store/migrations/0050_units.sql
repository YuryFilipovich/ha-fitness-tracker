-- How a person wants to read distances and weights. Everything stays saved in metres,
-- grams and millimetres, so this changes no record.
ALTER TABLE people ADD COLUMN distance_unit TEXT NOT NULL DEFAULT 'km' CHECK (distance_unit IN ('km', 'mi'));
ALTER TABLE people ADD COLUMN weight_unit TEXT NOT NULL DEFAULT 'kg' CHECK (weight_unit IN ('kg', 'lb'));

-- A shared target of 100 miles is no whole number of kilometres. Where this is set, it
-- is the exact target of a running challenge in metres, and target is it in whole km.
ALTER TABLE challenges ADD COLUMN target_m INTEGER CHECK (target_m > 0);
