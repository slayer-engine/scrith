#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
GOWORK=off go tool mockgen -source shelf.go \
	-destination mocks/shelf.go -package mocks
