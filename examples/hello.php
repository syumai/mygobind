<?php
$win = MyGoBind::newWindow(["Title" => "PHP", "Width" => 500, "Height" => 320]);
MyGoBind::pageLoadHTML($win, "<h1>Hello from PHP</h1>", "");
