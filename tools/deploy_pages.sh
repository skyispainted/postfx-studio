#!/usr/bin/env bash
# Publish the web page (and only the web page) to GitHub Pages.
#
#   tools/deploy_pages.sh git@github.com:<user>/<repo>.git
#
# Builds web/engine.js, then commits index.html, app.js, style.css and
# engine.js to the repo's gh-pages branch.  Source code is not pushed.
# The page then lives at https://<user>.github.io/<repo>/.
# Never force-pushes: each deploy is a normal commit on gh-pages.
set -euo pipefail
cd "$(dirname "$0")/.."
remote="${1:?usage: tools/deploy_pages.sh <git remote url>}"
dir=.pages

./build.sh > /dev/null

if [ ! -d "$dir/.git" ]; then
  mkdir -p "$dir"
  git -C "$dir" init -q
  git -C "$dir" remote add origin "$remote"
  if git -C "$dir" fetch -q origin gh-pages 2>/dev/null; then
    git -C "$dir" checkout -q -b gh-pages FETCH_HEAD
  else
    git -C "$dir" checkout -q --orphan gh-pages
  fi
fi
git -C "$dir" remote set-url origin "$remote"

for f in ui.js app.js studio-media.js style.css engine.js; do
  cp "web/$f" "$dir/$f"
done
# Version the asset URLs so browsers fetch the new engine after a deploy
# instead of running a cached one.
ver="$(git rev-parse --short HEAD)"
sed -E "s/(src|href)=\"(engine\.js|ui\.js|app\.js|studio-media\.js|style\.css)\"/\1=\"\2?v=$ver\"/g" \
  web/index.html > "$dir/index.html"
for f in README.md LICENSE THIRD_PARTY_NOTICES.md; do
  cp "$f" "$dir/$f"
done
touch "$dir/.nojekyll"

git -C "$dir" add -A
if git -C "$dir" diff --cached --quiet; then
  echo "没有变化，不用发布"
  exit 0
fi
git -C "$dir" -c user.name="$(git config user.name)" -c user.email="$(git config user.email)" \
  commit -q -m "deploy $(date '+%Y-%m-%d %H:%M')"
git -C "$dir" push -q origin gh-pages
echo "已推送 gh-pages -> $remote"
