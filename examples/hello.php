<?php
use MyGoBind as MyGo;
$win = MyGo::newWindow(["title" => "PHP", "width" => 500, "height" => 320]);
MyGo::pageLoadHtml($win, "<h1>Hello from PHP</h1>");
