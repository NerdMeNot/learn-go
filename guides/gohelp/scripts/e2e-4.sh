echo "# the corpus: eleven pages of the Go modules documentation, and the two frozen question files"
sh_ 'ls /gohelp/docs; sha256sum /gohelp/docs/questions*.json'

echo "# index with the real model (all-MiniLM-L6-v2, 384 numbers per chunk), in this process, no network"
cd /tmp/work
run gohelp index -index /tmp/work/idx.gob -model-dir /gohelp/.model -cache /tmp/work/emb.gob /gohelp/docs 2>/dev/null
echo "# the same again: every vector comes from the cache"
run gohelp index -index /tmp/work/idx.gob -model-dir /gohelp/.model -cache /tmp/work/emb.gob /gohelp/docs 2>/dev/null

echo "# eval on the 52 questions the setups were tuned on, then the 24 held-out ones"
run gohelp eval -index /tmp/work/idx.gob -model-dir /gohelp/.model -questions /gohelp/docs/questions.json
run gohelp eval -index /tmp/work/idx.gob -model-dir /gohelp/.model -questions /gohelp/docs/questions-test.json

echo "# a question file that was edited after it was frozen is refused"
sed "s/How do I/How might I/" /gohelp/docs/questions.json > /tmp/work/questions.json
run gohelp eval -index /tmp/work/idx.gob -model-dir /gohelp/.model -questions /tmp/work/questions.json

echo "# the index remembers which model built it"
run gohelp eval -index /tmp/work/idx.gob -embedder hash -questions /gohelp/docs/questions.json

echo "# the stand-in embedder (no weights): the keyword half is exact, the vector half is weak, and that is all it is for"
run gohelp index -embedder hash -index /tmp/work/hash.gob -cache "" /gohelp/docs 2>/dev/null
run gohelp eval -embedder hash -index /tmp/work/hash.gob -questions /gohelp/docs/questions.json

echo "# ask with search_docs attached"
serve -scenario /gohelp/scenarios/search-docs.json -gap 5ms
run gohelp ask -no-tools -index /tmp/work/idx.gob -model-dir /gohelp/.model "how do I use a local copy of a module?"
