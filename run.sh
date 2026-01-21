#!/bin/bash
go build -buildmode=plugin -o sample-plugin.so ./plugin
go run ./app
