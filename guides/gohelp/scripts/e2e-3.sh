mkdir -p /tmp/work/blog && cp -R /gohelp/testdata/blog/. /tmp/work/blog/ && cd /tmp/work/blog

echo "# what a client sees when it asks the server for its tools (gohelp is the client)"
run gohelp mcp tools -- godoc-mcp -root /tmp/work/blog

echo "# the same conversation by hand: eight lines in, newline-delimited JSON-RPC out, nothing else on stdout (replies come back in the order they finish, matched by id)"
cat > /tmp/in.jsonl <<'J'
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"by-hand","version":"0"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"go_doc","arguments":{"symbol":"strings.Builder.WriteString"}}}
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"go_doc","arguments":{"symbol":"-all"}}}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"go_doc","arguments":{"symbol":"strings","dir":".."}}}
{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"go_doc","arguments":{"symbol":"nosuchtool"}}}
{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"delete_everything","arguments":{}}}
J
printf '$ godoc-mcp -root /tmp/work/blog < in.jsonl 2>/tmp/stderr | cut -c1-400\n'
godoc-mcp -root /tmp/work/blog < /tmp/in.jsonl 2>/tmp/stderr | cut -c1-400; echo "[exit $?]"; echo "stderr: $(wc -c < /tmp/stderr) bytes"; echo

echo "# gohelp ask with the server attached: go_doc is read-only, so nobody is asked"
serve -scenario /gohelp/scenarios/go-doc.json -gap 5ms
run gohelp ask -no-tools -mcp "godoc-mcp -root /tmp/work/blog" "how do I append to a strings.Builder?"

echo "# the model asks for a method that does not exist: go doc says so, and the model reads it"
serve -scenario /gohelp/scenarios/go-doc-no-such-symbol.json -gap 5ms
run gohelp ask -no-tools -mcp "godoc-mcp -root /tmp/work/blog" "how do I write everything?"

echo "# the model sends something that looks like a flag"
serve -scenario /gohelp/scenarios/go-doc-flag.json -gap 5ms
run gohelp ask -no-tools -mcp "godoc-mcp -root /tmp/work/blog" "start a server"

echo "# what goes wrong if the server prints a banner to stdout: the client gives up, and says why"
run gohelp mcp tools -- sh -c 'echo "godoc server starting..."; cat'
