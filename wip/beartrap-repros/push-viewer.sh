#!/usr/bin/env bash
set -euo pipefail

root=$(git rev-parse --show-toplevel)
ctl=/home/lestrrat/dev/src/github.com/lestrrat-3d/decad-viewer/.tmp/decad-viewer-ctl
token=/home/lestrrat/dev/src/github.com/lestrrat/hq/.tmp/viewer-token.txt
dest=/home/lestrrat/dev/src/github.com/lestrrat/hq/.tmp/cube-clamp-view/beartrap
url=http://100.124.57.9:8090

if [[ ${BEARTRAP_SCOPED:-} != 1 ]]; then
  exec systemd-run --user --scope -p CPUQuota=300% -p MemoryMax=3G -p MemorySwapMax=0 \
    env GOMAXPROCS=2 BEARTRAP_SCOPED=1 nice -n 10 bash "$0"
fi
cd "$root"
mkdir -p .tmp "$dest"
export DECAD_VIEWER_TOKEN="$(cat "$token")"
viewer() { "$ctl" -url "$url" "$@"; }
state=$(viewer state)
if [[ $(jq -r '.online' <<< "$state") != true ]]; then
  echo "Open the viewer and enter its access token before running this script." >&2
  exit 1
fi
go run ./wip/beartrap-repros/jaw-arm-early
go run ./wip/beartrap-repros/base-root -square-post-roots
go run ./wip/beartrap-repros/cup-join
go run ./wip/beartrap-repros/scene
for part in jaw base-square-post-roots cup; do
  viewer load ".tmp/beartrap-final-$part.step" > /dev/null
  viewer camera.preset '{"name":"iso"}' > /dev/null
  sleep 1
  viewer screenshot.capture > ".tmp/beartrap-final-$part.png"
  cp ".tmp/beartrap-final-$part.png" "$dest/"
  sleep 1
done
viewer load .tmp/beartrap-final-scene.dcs > /dev/null
viewer camera.preset '{"name":"iso"}' > /dev/null
sleep 1
viewer screenshot.capture > .tmp/beartrap-final-scene.png
cp .tmp/beartrap-final-scene.png "$dest/"
viewer state
