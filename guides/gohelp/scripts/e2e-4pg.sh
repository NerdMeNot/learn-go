cd /tmp/work
echo "# $(psql -Atc 'select version()' root | cut -d, -f1)"
echo "# index into PostgreSQL: the connection string is in GOHELP_PG (set by the script), never on the command line"
run gohelp index -index postgres -model-dir /gohelp/.model -cache /tmp/work/emb.gob /gohelp/docs 2>/dev/null
sh_ "psql -Atc \"select 'pgvector ' || extversion from pg_extension where extname = 'vector'\" root"
sh_ "psql -Atc 'select count(*), min(length(body)), max(length(body)) from gohelp_chunks' root"
sh_ "psql -c '\\d gohelp_chunks' root | head -20"
run gohelp eval -index postgres -model-dir /gohelp/.model -questions /gohelp/docs/questions.json
echo "# a connection string as an argument is refused"
run gohelp eval -index "postgres://root:hunter2@localhost/root" -model-dir /gohelp/.model -questions /gohelp/docs/questions.json
echo "# the search the database runs"
sh_ "psql -c \"select id, doc, round((1 - (embedding <=> (select embedding from gohelp_chunks where id = 3)))::numeric, 4) as cosine from gohelp_chunks order by embedding <=> (select embedding from gohelp_chunks where id = 3) limit 3\" root"
