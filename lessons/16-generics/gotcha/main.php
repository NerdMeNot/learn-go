<?php
$tags = json_decode('["go", "web", "go", ["a", "b"]]', true);
echo "tags: ", count($tags), "\n";
echo "unique: ", json_encode(array_values(array_unique($tags, SORT_REGULAR))), "\n";
