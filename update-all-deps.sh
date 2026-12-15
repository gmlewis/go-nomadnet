#!/usr/bin/env bash
# -*- compile-command: "./update-all-deps.sh"; -*-
#
# Copyright 2026 Glenn Lewis. All rights reserved.
#
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU General Public License as published by
# the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# This program is distributed in the hope that it will be useful,
# but WITHOUT ANY WARRANTY; without even the implied warranty of
# MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
# GNU General Public License for more details.
#
# You should have received a copy of the GNU General Public License
# along with this program. If not, see <https://www.gnu.org/licenses/>.

# update-all-deps.sh upgrades every module in this repository to the newest
# available versions of its dependencies, then tidies each module's go.mod and
# go.sum. The repository is not a single module: the root go.mod and every
# nested go.mod under cmd/ (for example cmd/gornsd/go.mod) are separate
# modules, each with its own dependency graph, so each one is updated on its
# own.
#
# GOWORK is turned off for every command. go.work exists for editors and gopls
# only; resolving against the workspace's union build list could let one
# module's requirements mask another module's missing or stale ones, and the
# repository's own rule is that scripts must work with GOWORK=off.
#
# Usage:
#   ./update-all-deps.sh

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${REPO_ROOT}"

if ! command -v go >/dev/null 2>&1; then
	echo "error: go toolchain not found in PATH" >&2
	exit 1
fi

# The repository's own module is not an external dependency: the nested
# command modules require it only so that the replace directive below them has
# something to replace, and they pin it at a v0.0.0 placeholder that marks the
# checkout as the source of truth. go get -u would otherwise rewrite that
# placeholder to the newest published tag, so each module's version is
# captured before the upgrade and restored afterwards.
ROOT_MODULE="$(GOWORK=off go list -m)"

modules_file="$(mktemp)"
trap 'rm -f "${modules_file}"' EXIT

# One module per go.mod. The root's path becomes "." so it is listed (and
# handled) first. vendor/ and .git/ never hold modules to update.
find . -name go.mod -not -path './.git/*' -not -path '*/vendor/*' -print |
	sed 's|/go\.mod$||' |
	sort >"${modules_file}"

while IFS= read -r module_dir; do
	echo "==> ${module_dir}: updating dependencies to latest"
	(
		cd "${module_dir}"
		self_version="$(GOWORK=off go list -m -f '{{.Version}}' "${ROOT_MODULE}" 2>/dev/null || true)"
		GOWORK=off go get -u -t ./...
		if [[ -n "${self_version}" ]]; then
			GOWORK=off go mod edit -require="${ROOT_MODULE}@${self_version}"
		fi
		GOWORK=off go mod tidy
	)
done <"${modules_file}"

echo "All modules updated to their latest dependencies and tidied."
