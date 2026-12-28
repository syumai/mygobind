<?php
use MyGoBind as MyGo;

$test = in_array('--smoke', MyGo::args(), true);
$window = MyGo::newWindow(['title' => 'Laravel', 'hidden' => $test]);
if ($test) {
    MyGo::pageOnDidFinishLoad($window, function () use ($window) {
        static $step = 0;
        $title = MyGo::pageEval($window, "document.querySelector('h1')?.textContent");
        if ($title !== 'Tokyo on foot') {
            throw new Exception('Unexpected page: '.MyGo::pageEval($window, 'document.body.innerText'));
        }
        if (!$step++) {
            MyGo::pageEval($window, 'document.querySelector(\'a[href="?minutes=40"]\').click()');
        } else {
            $filter = MyGo::pageEval($window, "document.querySelector('a[aria-current]')?.textContent");
            if ($filter !== 'Up to 40 min') throw new Exception("Wrong filter: ".$filter);
            MyGo::appQuit();
        }
    });
}
MyGo::pageLoadUrl($window, 'app://localhost/');
