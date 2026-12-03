#!/bin/bash

# This shell is executed before docker build, after gf build.
set -eu
mkdir -p ./temp/linux_amd64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ./temp/linux_amd64/mojing_firmware_ops ./scripts/mojing_firmware_ops
