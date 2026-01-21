#!/bin/bash
go build -gcflags="all=-N -l" -buildmode=plugin -o sample-plugin.so ./plugin
dlv debug --headless --listen=:2345 --api-version=2  --log --log-output=dap,debugger,rpc ./app