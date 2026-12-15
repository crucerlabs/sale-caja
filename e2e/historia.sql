-- Gives the README's Análisis capture four weeks of history: copies of today's paid bills on earlier days,
-- busier at the end of the week and in the evening. Only `make capturas` runs it, on the local test store.
INSERT INTO sales (id, install_id, lines, total_cents, created_at, payment_id, paid_at)
SELECT uuidv7(), s.install_id, s.lines, s.total_cents, at, uuidv7(), at
FROM (SELECT *, row_number() OVER (ORDER BY paid_at) AS bill FROM sales WHERE paid_at IS NOT NULL) s,
	generate_series(1, 27) back,
	generate_series(1, 5) slot,
	LATERAL (SELECT ((now() AT TIME ZONE 'America/Mexico_City')::date - back) AS day) d,
	LATERAL (SELECT (d.day + make_interval(hours => (ARRAY[19, 8, 13, 20, 17])[slot], mins => ((back * 7 + bill * 13) % 55)::int))
		AT TIME ZONE 'America/Mexico_City' AS at) t
-- How many of the bills each hour gets: evenings most, and every hour more from Friday to Sunday.
WHERE bill <= (ARRAY[3, 1, 1, 2, 1])[slot] + CASE WHEN extract(isodow FROM d.day) >= 5 THEN 1 ELSE 0 END
	AND (slot <> 5 OR extract(isodow FROM d.day) >= 5)
	AND (back + slot) % 4 <> 0;
