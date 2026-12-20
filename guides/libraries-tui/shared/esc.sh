#!/bin/sh
# Runs a command in a pseudo-terminal, as a terminal would, and prints what it
# wrote with the escape codes visible: the ESC byte is shown as ^[.
script -qec "$*" /dev/null | tr -d '\r' | sed 's/\x1b/^[/g'
