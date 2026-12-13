# Request_Listener Architecture

Shows the HTTP requests a given client IP sends to the service, live. Any request is recorded and echoed back with details.

```
any HTTP request ──► RequestListener handler ──► in-memory store (last 500 per origin)
                                    └──► Broadcaster (pub/sub over channels)
                                              └──► WebSocket (/ws) ──► Vue frontend (/index)
```

- A mutex-guarded `Broadcaster` fans events out to per-subscriber channels, filtered by origin IP.
- The store is a bounded ring per client, so memory stays flat.
- Go serves the built Vue app, and a single container is deployed.

**Skills shown:** Go concurrency (channels, `sync.RWMutex`), WebSockets, real-time UI, bounded-memory design.
