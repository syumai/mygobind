use strict;
use warnings;
my $w = MyGoBind::new_window({Title => "Perl", Hidden => JSON::PP::true()});
MyGoBind::page_on_did_finish_load($w, sub {
    die "unexpected page" unless MyGoBind::page_eval($w, "document.body.textContent") eq "Hello";
    MyGoBind::app_quit();
});
MyGoBind::page_load_html($w, "<body>Hello</body>", "");
