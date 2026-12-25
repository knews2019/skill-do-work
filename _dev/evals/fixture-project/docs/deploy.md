# Deploy

The owner does this by hand from the operator Mac.

1. `ssh lantern-prod`
2. `cd /srv/lantern && git pull --ff-only`
3. `bash ops/restart-shop.sh`
