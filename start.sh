#!/bin/sh
set -eu

/usr/local/bin/server &
exec nginx -g 'daemon off;'
