use strict;
use warnings;
my $win = MyGoBind::new_window({Title => "Perl", Width => 500, Height => 320});
MyGoBind::page_load_html($win, "<h1>Hello from Perl</h1>", "");
