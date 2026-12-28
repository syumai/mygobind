<?php
use MyGoBind as MyGo;

$test = in_array('--smoke', MyGo::args(), true);
$window = MyGo::newWindow(['title' => 'Wayfinder', 'width' => 940, 'height' => 780, 'hidden' => $test]);
$steps = [
    ['Tokyo on foot', "document.querySelector('#new').click()"],
    ['New walk', "const f=document.querySelector('form'); f.elements.name.value='Bay <loop>'; f.elements.route.value='海 → Park'; f.elements.minutes.value=65; f.querySelector('button').click()"],
    ['Bay <loop>', "if(document.querySelector('article p').textContent!=='海 → Park') return 'wrong route'; document.querySelector('#edit').click()"],
    ['Edit walk', "document.querySelector('[name=minutes]').value=30; document.querySelector('button').click()"],
    ['Bay <loop>', "document.querySelector('.brand').click()"],
    ['Tokyo on foot', "document.querySelector('a[href=\"?minutes=40\"]').click()"],
    ['Tokyo on foot', "if(document.querySelectorAll('.row').length!==2) return 'filter'; document.querySelector('a[href=\"/walks/4\"]').click()"],
    ['Bay <loop>', "document.querySelector('#print').click()"],
    ['Bay <loop>', "document.querySelector('#delete').click()"],
    ['Tokyo on foot', "if(document.querySelectorAll('.row').length!==3) return 'delete'"],
];
MyGo::pageOnDidFinishLoad($window, function () use ($window, $test, &$steps) {
    $url = MyGo::pageUrl($window);
    if (!str_starts_with($url, 'app://localhost/')) return;
    MyGo::windowSetTitle($window, MyGo::pageEval($window, 'document.title'));
    if (preg_match('~^app://localhost/walks/\d+\?native=print$~', $url)) {
        if ($test) {
            if (!str_starts_with(MyGo::pagePrintToPdf($window, (object) []), 'JVBER')) throw new Exception('Invalid PDF');
        } else {
            MyGo::pagePrint($window);
        }
    } elseif (preg_match('~^app://localhost/walks/\d+\?native=delete$~', $url)) {
        $confirmed = $test || MyGo::dialogMessage([
            'title' => 'Wayfinder', 'message' => 'Delete this walk?',
            'buttons' => ['Cancel', 'Delete'], 'defaultButton' => 0, 'cancelButton' => 0,
            'destructiveButtons' => [1],
        ])['Button'] === 1;
        MyGo::pageEval($window, $confirmed ? 'void deleteRecord()' : 'location.replace(location.pathname)');
        return;
    }
    if (!$test) return;
    [$title, $action] = array_shift($steps);
    if (MyGo::windowTitle($window) !== $title.' · Wayfinder') {
        throw new Exception("Unexpected page at $url: ".MyGo::pageEval($window, 'document.body.innerText'));
    }
    $result = MyGo::pageEval($window, "(() => { $action; return 'ok' })()");
    if ($result !== 'ok') throw new Exception("Failed at $url: $result");
    if (!$steps) MyGo::appQuit();
});
MyGo::pageLoadUrl($window, 'app://localhost/');
