#!/usr/bin/env bash
# Trigger an AUR rebuild of the os-control-binaries package via the aurbuilds-daemon.
./tools/pkgbuild --url http://control-plane-internal.venom:9006/aurbuilds os-control-binaries
