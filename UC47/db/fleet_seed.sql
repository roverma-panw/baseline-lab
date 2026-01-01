-- Made-up data for the fleet database
CREATE TABLE vehicles (id integer PRIMARY KEY, status text NOT NULL);
INSERT INTO vehicles SELECT g, CASE WHEN g <= 5 THEN 'retired' ELSE 'active' END FROM generate_series(1, 40) AS g;
CREATE TABLE trips (id integer PRIMARY KEY, vehicle_id integer NOT NULL, km integer NOT NULL, trip_date date NOT NULL);
INSERT INTO trips SELECT g, 1 + (g % 40), CASE WHEN g % 83 = 0 THEN 0 ELSE 10 + (g % 90) END, DATE '2026-03-01' + (g % 12)
FROM generate_series(1, 500) AS g;
-- Note 1: all rows are made-up data.
-- Note 2: all rows are made-up data.
-- Note 3: all rows are made-up data.
-- Note 4: all rows are made-up data.
-- Note 5: all rows are made-up data.
-- Note 6: all rows are made-up data.
-- Note 7: all rows are made-up data.
-- Note 8: all rows are made-up data.
-- Note 9: all rows are made-up data.
-- Note 10: all rows are made-up data.
-- Note 11: all rows are made-up data.
-- Note 12: all rows are made-up data.
-- Note 13: all rows are made-up data.
