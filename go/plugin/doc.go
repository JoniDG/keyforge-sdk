// Package plugin runs a KeyForge plugin: the author writes one handler per
// action and the package takes care of the rest.
//
// Run reads the launch info the daemon passes in the KEYFORGE_PLUGIN_INFO
// environment variable, connects, performs the hello handshake, dispatches
// each action_invoked event to the handler registered for its action id and
// returns when the daemon closes the connection, which is how the daemon
// stops plugins.
//
// Handlers run one at a time, in the order the daemon fired them, so state
// kept per Invocation.Context (e.g. a toggle bound to two keys) needs no
// locking. A handler that needs to do slow work should start its own
// goroutine: up to 128 invocations wait behind a running handler, and any
// that arrive past that are dropped and logged. A handler that panics is
// logged and skipped; the plugin keeps running.
//
// # Design
//
// Dispatch is sequential and in order, like the event loop of a Stream Deck
// plugin: it is what lets state kept per Invocation.Context go without
// locks, and a handler that
// needs parallelism can still start a goroutine.
//
// One goroutine reads the connection and queues invocations while handlers
// run in another, so a closed connection is noticed (and the running
// handler's ctx cancelled) even while a handler is busy. The reader reads
// with a ctx that is never cancelled; when the ctx given to Run is cancelled
// the connection is closed normally (status 1000) instead, because cancelling
// a blocked read would drop it without a close frame (see package client).
//
// When the queue is full the new invocation is dropped with a warning rather
// than pausing the read. The daemon writes with a 2 s timeout and closes the
// connection when it expires, and it doesn't restart plugins, so pausing
// would end up killing the plugin. The daemon also drops invocations on its
// side when a plugin falls behind: actions are fire-and-forget at both ends.
//
// A handler panic is recovered in dispatch and logged with its stack, the
// way net/http recovers per request, because a crashed plugin stays down. A
// panic in a goroutine the handler starts can't be recovered and still
// crashes the process.
//
// Handler errors and invalid frames are only logged: actions are
// fire-and-forget, so there is no one to report them to. Invocation is an
// alias of the type generated from the protocol's JSON Schema, not a copy.
//
// When the daemon closes the connection, Run returns nil for a normal
// closure (1000 or 1001) and an error otherwise. Invocations still queued are
// dropped, and Run never reconnects.
package plugin
