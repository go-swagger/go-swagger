#!/usr/bin/env bash
# SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
# SPDX-License-Identifier: Apache-2.0
#
# Fetches the playground shortcode of github.com/go-openapi/playground into
# themes/playground-hugo, which hugo.yaml mounts on layouts/. Run it once before
# `hugo server`; update-doc.yml runs it before each build.
#
# Bump the version with the @go-openapi/playground version in
# ../../codegen-playground/web/package.json. Take the hash from the release's .sha256 file.
set -euo pipefail

version=v0.2.0
sha256=08faef47544163d4afe4bf3befed543de2a2901a3fe91de9216923d7cc90bb31

cd "$(dirname "$0")"
target=themes/playground-hugo

if [[ "$(cat "${target}/.version" 2>/dev/null)" == "${version}" ]]; then
  exit 0
fi

archive="$(mktemp)"
trap 'rm -f "${archive}"' EXIT

curl -fsSL --proto '=https' --tlsv1.2 -o "${archive}" \
  "https://github.com/go-openapi/playground/releases/download/${version}/playground-hugo-${version}.tar.gz"
echo "${sha256}  ${archive}" | sha256sum -c --quiet -

rm -rf "${target}"
mkdir -p "${target}"
tar -xzf "${archive}" -C "${target}"
echo "${version}" > "${target}/.version"
echo "playground shortcode ${version} -> ${target}"
