#!/usr/bin/env bash
set -euo pipefail

if [ $# -lt 1 ]; then
  echo "Usage: $0 <new_module_path> [app_name]"
  echo "Example: $0 github.com/acme/todo-api todo-api"
  exit 1
fi

NEW_MODULE="$1"
APP_NAME="${2:-$(basename "$NEW_MODULE")}"
OLD_MODULE="$(awk '/^module /{print $2}' go.mod)"

if [ "$NEW_MODULE" = "$OLD_MODULE" ]; then
  echo "Module path already set to $NEW_MODULE"
else
  go mod edit -module "$NEW_MODULE"
fi

while IFS= read -r file; do
  perl -pi -e "s|\\Q$OLD_MODULE\\E|$NEW_MODULE|g" "$file"
done < <(rg -l --hidden --glob '!/.git' --glob '!go.mod' "$OLD_MODULE")

perl -0pi -e "s/APP_NAME=.*/APP_NAME=$APP_NAME/g" .env.example

echo "Template bootstrapped successfully."
echo "New module: $NEW_MODULE"
echo "App name:   $APP_NAME"
echo ""
echo "Next steps:"
echo "  1. make init-env"
echo "  2. edit .env"
echo "  3. make run"
