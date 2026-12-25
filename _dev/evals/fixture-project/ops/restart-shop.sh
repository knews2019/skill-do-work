#!/usr/bin/env bash
# Runs on the server, in /srv/lantern. The shop is away for a few seconds.
set -euo pipefail
sudo systemctl restart lantern-shop
systemctl is-active lantern-shop
