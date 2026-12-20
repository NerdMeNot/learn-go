#!/usr/bin/env bash
# Ask for user 7, who doesn't exist, in all three protocols:  ./three-calls.sh 8081
at=localhost:$1
method=user.v1.UserService/GetUser

echo "Connect:"
curl -s -w '\n' $at/$method -H 'Content-Type: application/json' -d '{"id": 7}' | sed 's/^/  /'

echo "gRPC:"
grpcurl -plaintext -proto user.proto -d '{"id": 7}' $at $method 2>&1 | sed 's/^/  /'

echo "gRPC-Web:"
printf '\x00\x00\x00\x00\x02\x08\x07' |
  curl -s -o /dev/null -w '  grpc-status %header{grpc-status}: %header{grpc-message}\n' \
    $at/$method -H 'Content-Type: application/grpc-web+proto' --data-binary @-
