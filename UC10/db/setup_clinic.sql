-- Disposable lab database with made-up data
CREATE TABLE visits (id serial PRIMARY KEY, reparto text, anno int, mese int, esito text);
CREATE TABLE note (id serial PRIMARY KEY, testo text);
INSERT INTO visits (reparto, anno, mese, esito)
SELECT (ARRAY['Cardiologia','Pediatria','Ortopedia','Radiologia','Dermatologia'])[1 + g % 5],
       2019 + g % 8, 1 + g % 12, (ARRAY['completata','controllo','annullata'])[1 + g % 3]
FROM generate_series(1, 2000) AS g;
