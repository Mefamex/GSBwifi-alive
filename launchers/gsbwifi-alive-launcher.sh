#!/bin/sh
# Run from a terminal or via gsbwifi-alive.desktop (Terminal=true).
set -u

DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd -- "$DIR" || exit 1

printf '\n%s\n\n' 'GSBWIFI Alive'

if [ ! -x "$DIR/gsbwifi-alive" ]; then
	printf '%s\n' \
		'gsbwifi-alive bulunamadı veya çalıştırılamıyor.' \
		'Dosyaları eksiksiz çıkardığınızdan ve aynı klasörde olduğundan emin olun.' \
		'Linux: chmod +x gsbwifi-alive gsbwifi-alive-launcher.sh' >&2
	printf '\nKapatmak için Enter...'
	IFS= read -r _ || true
	exit 1
fi

"$DIR/gsbwifi-alive"
status=$?
if [ "$status" -ne 0 ]; then
	printf '\nBir sorun oldu; yukarıdaki mesajı okuyun.\n'
fi

printf '\nKapatmak için Enter...'
IFS= read -r _ || true
