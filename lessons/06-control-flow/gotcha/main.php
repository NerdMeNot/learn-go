<?php
$commands = ["add", "add", "quit", "add"];
$added = 0;
foreach ($commands as $cmd) {
    switch ($cmd) {
        case "add":
            $added++;
            break;
        case "quit":
            echo "quitting\n";
            break; // stop reading commands
    }
}
echo "added: $added\n";
