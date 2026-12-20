<?php
$team = ['ana', 'bo', 'cy', 'di'];
$rota = $team;               // arrays are values: this is a copy
array_splice($rota, 1, 1);   // changes $rota in place
echo "rota: ", json_encode($rota), PHP_EOL;
echo "team: ", json_encode($team), PHP_EOL;
