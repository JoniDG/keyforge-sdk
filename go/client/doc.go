// Package client connects to the KeyForge daemon over its local WebSocket:
// it performs the hello handshake and reads the events the daemon pushes.
//
// Plugin authors normally don't use this package directly; the plugin
// package builds on it and handles launch info, dispatch and shutdown.
//
// A plugin connection may only call hello, so the client exposes no other
// methods. The WebSocket URL carries an auth token: the client never includes
// it in the errors it returns.
//
// # Transport
//
// The connection uses github.com/coder/websocket, the same library as the
// daemon, so both ends share its defaults: frames are limited to 32 KiB, and
// a larger one closes the connection with status 1009. The Node and Python
// SDKs enforce the same limit to behave the same way.
//
// Cancelling the ctx of a ReadEvent that is already blocked drops the
// connection without a close frame, and the daemon sees an abnormal closure.
// A ctx that is already done when ReadEvent starts doesn't close it. Code
// that must stop cleanly, like the plugin package, should read with a ctx
// that is never cancelled and call Close (status 1000) to stop instead.
package client
