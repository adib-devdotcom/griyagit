#!/bin/sh
# Di-source oleh AppRun sebelum griyagit jalan (this_dir didefinisikan AppRun).
# libwebkit2gtk di-patch supaya nyari helper (WebKitWebProcess, dst) di path
# RELATIF "././/lib/x86_64-linux-gnu/webkit2gtk-4.1", jadi cwd harus $APPDIR/usr.
# Griyagit cuma pakai path absolut (~/.config, path repo), jadi cwd aman diubah.
cd "${APPDIR:-$this_dir}/usr" || cd "$this_dir/usr"
