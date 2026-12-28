<?php
use MyGoBind as MyGo;
if (getenv("MYGOBIND_SMOKE") !== "yes") throw new Exception("missing environment permission");
$w = MyGo::newWindow(["Title" => "PHP", "Hidden" => true]);
MyGo::pageOnDidFinishLoad($w, function () use ($w) {
    if (MyGo::pageEval($w, "document.body.textContent") !== "Hello") throw new Exception("unexpected page");
    MyGo::appQuit();
});
MyGo::pageLoadHtml($w, "<body>Hello</body>");
