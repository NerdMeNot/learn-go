<?php
$path = ["home", "ana"];
$path[] = "docs";

$photos = $path; // assignment copies the array
$photos[] = "photos";
$music = $path;
$music[] = "music";

echo "photos: [" . implode(" ", $photos) . "]\n";
echo "music: [" . implode(" ", $music) . "]\n";
