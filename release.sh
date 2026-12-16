#!/bin/bash
set -e

now=$(date +"%Y%m%d%H%M%S")
docker buildx build --platform linux/amd64 -t charwin00/soruxgpt-saas-audit:v1.6 --push .
echo "release success" $now
