#!/bin/bash
set -x

ls *.proto | xargs -I {} grpc create -p {} -o protocol --nogomod --rpconly --mock=false

#trpc create --protofile hello.proto --alias --protocol http
