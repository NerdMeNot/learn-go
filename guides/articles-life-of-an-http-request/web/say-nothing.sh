#!/usr/bin/env bash
# Connects to the server, and then never says a word. Hangs up after 30 seconds.
exec 3<>/dev/tcp/127.0.0.1/8080
sleep 30
