# Design discussion
This program was done pretty fast with the help of claude code. Most of the time was spent thinking about the 
requirements and learning go. Excluding learning go with https://go.dev/tour/, I would say I spent less than 3h on this.


## The most difficult part
The store was the trickiest part. The core challenge was keeping writes from different devices from blocking each other under concurrent load.

A single global mutex would have been simple but would serialize every request across all devices. Instead the store uses **two-level locking**: a store-level `RWMutex` only for map lookups (short, read-mostly), and a separate per-device `RWMutex` for appending data. Writes to device A never block writes to device B.

A subtler decision was in `GetStats`: rather than holding the device lock during metric computation, the store **copies** the slices first and releases the lock immediately. This keeps the critical section minimal and avoids holding a lock across potentially slow calculation logic.

## Change needed with different kind of metrics
The current `device` struct stores two typed slices (one per metric type). This works for two metrics but doesn't scale cleanly past that.

The most direct extension would be to generalize the store into a map of metric name → slice of values:

```go
type device struct {
    mu      sync.RWMutex
    metrics map[string][]IMetric
}
```

Each metric type (heartbeat, upload time, CPU temperature, packet loss, etc.) would be registered by name. 
New API endpoints or a generic `/metrics/{metric_name}` route would write into the appropriate slice. 

To make it even more extendable and readeable, we could have an Metric interface instead of a basic type like Float64 on the map.
At stats calculation, we would gather all the map keys and with a delegate the metric gathering to each specific type.

## runtime complexity

| Operation | Complexity | Notes |
|---|---|---|
| `POST /heartbeat` | O(1) | Append to slice under write lock |
| `POST /stats` | O(1) | Append to slice under write lock |
| `GET /stats` — copy | O(n) | n = heartbeats or upload times recorded |
| `GET /stats` — uptime | O(n) | One pass to build the dedup map, one pass to find min/max |
| `GET /stats` — avg upload | O(n) | Single-pass sum |

Overall `GET /stats` is O(n) in the number of data points recorded for that device. 
At one year of continuous operation (~525,600 entries), the computation is fast and the memory footprint is a few MB per device.

## Production
In production we wouldn't want to store the data in memory. We would have a datastore either sql or nsql depending on
the access patterns. Also depending on the requirements and usage (like the read/write ratio) the stats could be pre-calculated
either on a timebased recurrent manner or in an async queue with low priority at write.

Right now the project structure is flat, but with more complexity and engineers working on the projects, it would be best to
have a more structured approach.

Other concerns would need to be addressed like:
- authentication
- rate limit
- input validation
- resilience/up-time
- cloud scaling
- Async heavy load operations (stats calculation)
- Monitoring (Prometheus + Grafana)
...

## AI usage
I used claude code to build most of the code. I re-worded the requirements and added some extra requirements of my own like
doing TDD and offering manual testing steps. I asked questions about specific go idiome.

## How would you tackle security, testing and deployment?
### Security
Each device should have a way to authenticate themselves and be limited to only modify the data they own.
This could be done through certificate (mTLS) which seem to be the standard. I am more familiar with JWT/API key, but 
the downside is that api key rotation is not as clean vs mTLS.
### Testing
There is many things we could test like the authentication, the server under big load, auto-scaling, deployment, server crashing, etc.
### Deployment
It's probably best to deploy on a cloud provider for better uptime and less maintenance cost. We would want at least:
- CI/CD pipeline
- Auto-scaling or well provisionned instances (based on expected traffic)
- env variable for secrets
- Monitoring of our server (# of requests, latency, avg request time of our server and fleets, memory, etc.)
- Alerting (crash, memory usage, spike in request time, etc.)

## What I would do differently
- Git history: I usually ship small commits that does 1 thing. In this project I didn't initialize the git repo until I was done 🙈
- File structure: I find the structure of the project a bit too flat.
- Naming: I like brainstorming with others and some files in this project have dubious names like the models and handler file.
  I am not sure was the convention in go and decided with the time I had to leave it as it is.