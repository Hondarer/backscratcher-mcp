package channel

import (
	"log"
	"time"
)

// watchKeepalive (bridge only) pings the target after an idle Keepalive and closes the session when
// nothing arrives within KeepaliveTimeout. Any frame counts as proof of life, so regular traffic
// keeps the session without pings. It detects a half-open connection that neither end sees close.
func (c *Conn) watchKeepalive() {
	interval := c.opt.Keepalive
	timeout := c.opt.KeepaliveTimeout
	if timeout <= 0 {
		timeout = DefaultKeepaliveTimeout
	}
	c.lastRecv.Store(nowNano())
	timer := time.NewTimer(interval)
	defer timer.Stop()
	var nonce uint64
	for {
		if elapsed := time.Since(time.Unix(0, c.lastRecv.Load())); elapsed < interval {
			timer.Reset(interval - elapsed)
			select {
			case <-c.ctx.Done():
				return
			case <-timer.C:
			}
			continue
		}
		nonce++
		before := c.recvCount.Load()
		if c.sendImmediate(framePing, nonce) != nil {
			return
		}
		timer.Reset(timeout)
	wait:
		for {
			if c.recvCount.Load() > before {
				break wait
			}
			select {
			case <-c.ctx.Done():
				return
			case <-c.recvNotify:
			case <-timer.C:
				log.Printf("client channel: keepalive timed out after %v without response; closing the session", timeout)
				c.Close()
				return
			}
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
	}
}
