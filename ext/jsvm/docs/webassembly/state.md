---
title: Keeping state in JS
description: A .wasm program keeps nothing between calls. Keep its state in a JS variable or a record, pass it in with each call, and save what comes back. With a TinyGo example.
---

# Keeping state in JS

Each `run` or `runJSON` starts the `.wasm` program again with empty memory, so the program remembers nothing from the last call. When it works on a series (running totals, a rate, a game, a parser that resumes), your JS keeps the state:

1. Your JS takes the state from a variable or a record.
2. It passes the state in with the call.
3. The program returns the new state, and your JS saves it.

## The WebAssembly program

[`example/stats-tinygo`](../../wasm/example/stats-tinygo/main.go) keeps running statistics of a series of readings: count, mean, standard deviation, min and max. It uses [Welford's method](https://en.wikipedia.org/wiki/Algorithms_for_calculating_variance#Welford's_online_algorithm), so the state is five numbers however many readings it has seen. It has two functions:

- `add`: `{"state": <state or null>, "values": [...]}` → the new state
- `report`: a state → `{count, mean, stddev, min, max}`

```go
// State is everything the module needs to go on where the last call stopped. The app stores it as JSON.
type State struct {
	Count int     `json:"count"`
	Mean  float64 `json:"mean"`
	M2    float64 `json:"m2"` // the sum of squared distances from the mean
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
}

func main() {
	switch os.Args[1] {
	case "add":
		var in struct {
			State  *State    `json:"state"`
			Values []float64 `json:"values"`
		}
		decode(&in)
		s := State{}
		if in.State != nil {
			s = *in.State
		}
		for _, v := range in.Values {
			// ... update count, mean, m2, min, max
		}
		encode(s)
	case "report":
		// ... stddev = sqrt(m2 / count)
	default:
		fail("no_such_function", os.Args[1])
	}
}
```

Build it with [TinyGo](languages/tinygo.md):

```bash
tinygo build -target=wasip1 -opt=z -no-debug -scheduler=none -o pb_hooks/stats.pb.wasm .
```

It's 283 KB. Its first call compiles it (about 80 ms), and later calls take about 0.3 ms.

## State in a variable

For state you can lose on a restart, use a variable at the top of the file. Every request shares it:

```ts
// pb_pages/readings.ts
// POST /readings {"values": [21.5, 22]}: adds readings to the running statistics
const stats = require(__hooks + "/stats.pb.wasm")

let state: any = null

export function post(ctx: any) {
  const { values } = ctx.req.body() as { values: number[] }
  state = stats.runJSON({ state, values }, "add")
  return ctx.res.json(stats.runJSON(state, "report"))
}
```

```bash
curl -X POST localhost:8090/readings -H "Content-Type: application/json" -d '{"values":[21.5,22]}'
# {"count":2,"max":22,"mean":21.75,"min":21.5,"stddev":0.25}
curl -X POST localhost:8090/readings -H "Content-Type: application/json" -d '{"values":[23]}'
# {"count":3,"max":23,"mean":22.166666666666668,"min":21.5,"stddev":0.6236095644623232}
```

The variable is empty again after a restart, or a change to a file in `pb_pages/` or `pb_hooks/`.

## State in a record

Give the collection a JSON field for the state: here, a `sensors` collection with `name` (text) and `stats` (JSON). An API route takes new readings, runs them through the program with the sensor's state, and saves the new state on the record:

```ts
// pb_pages/sensors/[id]/readings.ts
// POST /sensors/{id}/readings {"values": [21.5, 22]}: adds readings to the sensor's running statistics
type Stats = { count: number; mean: number; m2: number; min: number; max: number } // the program's state
type Report = { count: number; mean: number; stddev: number; min: number; max: number }

const stats = require(__hooks + "/stats.pb.wasm")

export async function post(ctx: any) {
  const sensor = ctx.app.findRecordById("sensors", ctx.params.id)
  const { values } = ctx.req.body() as { values: number[] }

  const state: Stats | null = JSON.parse(sensor.getString("stats")) // null until the first readings
  const next: Stats = stats.runJSON({ state, values }, "add")

  sensor.set("stats", next)
  ctx.app.save(sensor)
  const report: Report = stats.runJSON(next, "report")
  return ctx.res.json(report)
}
```

```bash
curl -X POST localhost:8090/sensors/<id>/readings -H "Content-Type: application/json" -d '{"values":[21.5,22]}'
# {"count":2,"max":22,"mean":21.75,"min":21.5,"stddev":0.25}
```

The record now holds the state, `{"count":2,"m2":0.125,"max":22,"mean":21.75,"min":21.5}`, and the next readings start from it.

- **An empty JSON field reads as `"null"`**, so `JSON.parse` gives `null` the first time, and the program starts a new series.
- **`runJSON` throws when the program exits with an error**, here for readings that aren't numbers.
- **Two requests at once for the same sensor** can both read the same state, and the second save drops the first one's readings. If that matters, send a sensor's readings one at a time, or save them as records and fold them into the state from a cron job.

## Can the WebAssembly program keep the state itself?

Not with `run` and `runJSON`, which start it again for every call. That way one caller's data never reaches another's call.

A `.wasm` file that exports functions instead of being a WASI program does keep its memory between calls, because your JS
calls into one running copy. That memory is lost on a restart too.
