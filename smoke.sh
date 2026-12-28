#!/bin/sh
set -eu
exec go test -tags desktop -count=1 -timeout=20m -v -run '^TestDesktop(Project|Node|RubyFiles)?$' .
