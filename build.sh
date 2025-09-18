#!/bin/bash

set -x

# opus 编码依赖
yum install -y pkgconfig
# yum install -y opus-devel opusfile-devel

go mod tidy
go build
ls -al docker/
cp -r resources/ docker/