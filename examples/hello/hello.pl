use strict;
use warnings;
use MyGoBind qw(new_window page_load_html);
my $win = new_window({title => "Perl", width => 500, height => 320});
page_load_html($win, "<h1>Hello from Perl</h1>");
