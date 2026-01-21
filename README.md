# Go Plugin Remote process Debugger issue Demo

This repository demonstrates a bug in the JetBrains GoLand remote debugger when working with Go plugins.

## Overview

The project consists of:
- `plugin-api`: Defines the plugin interface.
- `plugin`: A sample plugin implementation.
- `app`: A main application that loads the plugin dynamically and runs a web server.

## The Issue

The goal is to demonstrate issues encountered when trying to remote debug the loaded plugin using GoLand. When attached to remote debugger IDE is unable to create breakpoint or create breakpoint in wrong file

## How to Run

1.  Build run app debug server using dlv:
    ```bash
    ./debug-srv.sh
    ```

2.  Attach remote debugger from GoLand to dlv server (default settings):

3.  Put breakpoint on `plugin/plugin.go`. You will dlv server log rpc call for creating break point with wrong `plugin.go` file
    ```shell
    debug layer=rpc <- RPCServer.CreateBreakpoint(rpc2.CreateBreakpointIn{"Breakpoint":{"id":0,"name":"","addr":0,"addrs":null,"addrpid":null,"file":"/Users/<username>/sdk/go1.25.5/src/plugin/plugin.go","line":12,"ExprString":"","Cond":"","HitCond":"","HitCondPerG":false,"continue":false,"traceReturn":false,"goroutine":false,"stacktrace":0,"LoadArgs":null,"LoadLocals":null,"WatchExpr":"","WatchType":0,"hitCount":null,"totalHitCount":0,"disabled":false,"RootFuncName":"","TraceFollowCalls":0},"LocExpr":"","SubstitutePathRules":null,"Suspended":false})
    ```
    log says it trying to put BP in `/Users/<username>/sdk/go1.25.5/src/plugin/plugin.go`
4. Stop the debugging and server
5. Rename `plugin/plugin.go` to some random file name `plugin/plugin_dsadfsa.go` 
6. Repeat remote debuggign process from step 1 to 3
7. No `RPCServer.CreateBreakpoint` is logged in the debugger