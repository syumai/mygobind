use strict;
use warnings;
use MyGoBind qw(new_window page_on_did_finish_load page_eval app_quit page_load_html);
die "missing environment permission" unless ($ENV{MYGOBIND_SMOKE} // "") eq "yes";
my $w = new_window({Title => "Perl", Hidden => JSON::PP::true()});
page_on_did_finish_load($w, sub {
    die "unexpected page" unless page_eval($w, "document.body.textContent") eq "Hello";
    app_quit();
});
page_load_html($w, "<body>Hello</body>");
