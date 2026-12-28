<?php
$w = MyGoBind::newWindow(["Title" => "PHP", "Hidden" => true]);
MyGoBind::pageOnDidFinishLoad($w, function () use ($w) {
    if (MyGoBind::pageEval($w, "document.body.textContent") !== "Hello") throw new Exception("unexpected page");
    MyGoBind::appQuit();
});
MyGoBind::pageLoadHTML($w, "<body>Hello</body>", "");
