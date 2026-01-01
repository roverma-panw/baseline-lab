-- Made-up data for the shipments database (MySQL 8)
CREATE TABLE shipments (id INT PRIMARY KEY, status VARCHAR(12) NOT NULL, carrier VARCHAR(8) NOT NULL,
                        weight_kg DECIMAL(8,2) NOT NULL, pickup_date DATE NOT NULL);
INSERT INTO shipments
WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 300)
SELECT i, CASE WHEN i <= 40 THEN 'CANCELLED' WHEN i % 2 = 0 THEN 'DELIVERED' ELSE 'IN_TRANSIT' END,
       CONCAT('C', LPAD(i % 25, 3, '0')), 5 + (i % 90), DATE_ADD('2024-06-01', INTERVAL i DAY)
FROM n;
CREATE TABLE shipments_staging AS SELECT * FROM shipments;
