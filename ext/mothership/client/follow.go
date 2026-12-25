package client

import (
	"context"
	"errors"
	"sync"
	"time"

	cachev1 "pocketone.dev/ext/contracts/cache/v1"
	"pocketone.dev/ext/contracts/types/instance/v1"
	"pocketone.dev/ext/extkit"
)

// followers is how many instances are asked for at once after a reconnect.
const followers = 4

// followHeld asks again, on the new stream (generation gen), for the instances the host was handed before it. A new
// stream watches nothing, and an app that is running may get no request that would ask for it, so without this the
// host would miss a power-off, a suspension or a changed setting. ctx is the stream's: the next stream starts over.
//
// Instances that can't be running here (blocked, or on another edge) wait for a request, and the standing set follows
// itself.
func (c *Client) followHeld(ctx context.Context, items *cachev1.Items[*entry], gen uint64, conn string) {
	c.mu.Lock()
	var held []instancetypesv1.Instance
	for id, inst := range c.served {
		if inst.Remote == "" && inst.Blocked == nil && !c.isStandingLocked(id) {
			held = append(held, inst)
		}
	}
	c.mu.Unlock()

	slots := make(chan struct{}, followers)
	var wg sync.WaitGroup
	defer wg.Wait()
	for _, inst := range held {
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			return
		}
		wg.Add(1)
		go func() {
			defer extkit.Recover(nil, "client: Client.followHeld")
			defer func() { <-slots; wg.Done() }()
			c.follow(ctx, items, gen, conn, inst)
		}()
	}
}

// follow asks for each of inst's hostnames until all are answered or the stream ends. The answers reach the host as
// changes (noteServed); an instance that none of its hostnames answers any more is dropped.
func (c *Client) follow(ctx context.Context, items *cachev1.Items[*entry], gen uint64, conn string, inst instancetypesv1.Instance) {
	hosts := inst.Hosts
	for wait := c.followRetry; ; wait = min(2*wait, 30*time.Second) {
		var left []string
		var last error
		for _, h := range hosts {
			_, err := c.lookupOnStream(ctx, items, gen, conn, h)
			if ctx.Err() != nil || errors.Is(err, errReset) {
				return
			}
			if err != nil {
				left, last = append(left, h), err
			}
		}
		if hosts = left; len(hosts) == 0 {
			break
		}
		c.log.Warn("mothership: couldn't follow an instance after reconnecting; retrying", "id", inst.ID, "hosts", hosts, "in", wait, "error", last)
		sleep(ctx, wait)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.served[inst.ID]; ok && c.gen == gen && len(c.byID[inst.ID]) == 0 && !c.isStandingLocked(inst.ID) {
		delete(c.served, inst.ID)
		c.emitLocked(instancetypesv1.Change{Kind: instancetypesv1.Delete, Instance: instancetypesv1.Instance{ID: inst.ID}})
	}
}

// noteInBand tells the host about an instance answered in the reply, so it is held, and followed once a stream is
// back. An answer from before the current stream, or for an instance the stream already follows, is left out: what
// came on the stream is newer.
func (c *Client) noteInBand(gen uint64, inst instancetypesv1.Instance) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gen != gen || c.conn != "" && len(c.byID[inst.ID]) > 0 {
		return
	}
	c.serveLocked(inst)
}
