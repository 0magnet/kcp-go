package kcp

import "testing"

// delayPath is a path with a round trip of base ms that delivers rate packets
// per ms. A window above what it holds waits, which shows in the RTT.
type delayPath struct {
	base, rate uint32
	now, sn    uint32
}

func (p *delayPath) round(d *delayCwnd, limited bool, lost uint32) {
	wnd := max(d.wnd, delayInit)
	rtt := max(p.base, wnd/p.rate)
	p.now += rtt
	d.sample(int32(rtt))
	d.limited = limited
	d.sent, d.lost = wnd, lost
	next := p.sn + wnd
	d.acked(p.now, p.sn, next, 1024)
	p.sn = next
}

func TestDelayCwndFillsThePathWithAShortQueue(t *testing.T) {
	for _, p := range []*delayPath{{base: 20, rate: 5}, {base: 100, rate: 2}, {base: 50, rate: 10}} {
		var d delayCwnd
		held := p.base * p.rate
		for range 60 {
			p.round(&d, true, 1) // a lost packet per round is no reason to slow down
		}
		if d.wnd < held || d.wnd > held+3*delayQueue+delayJitter*p.rate {
			t.Errorf("base %d rate %d: window %d, the path holds %d", p.base, p.rate, d.wnd, held)
		}
		// The path becomes four times slower.
		p.rate = max(p.rate/4, 1)
		held = p.base * p.rate
		for range 600 {
			p.round(&d, true, 0)
		}
		if d.wnd > held+3*delayQueue+delayJitter*p.rate {
			t.Errorf("base %d rate %d: window %d stayed high, the path holds %d", p.base, p.rate, d.wnd, held)
		}
	}
}

func TestDelayCwndShrinksOnHeavyLoss(t *testing.T) {
	var d delayCwnd
	p := &delayPath{base: 50, rate: 20}
	for range 20 {
		p.round(&d, true, 0)
	}
	before := d.wnd
	for range 5 {
		p.round(&d, true, d.wnd/3)
	}
	if d.wnd > before/2 {
		t.Errorf("window %d after heavy loss, before %d", d.wnd, before)
	}
	for range 50 {
		p.round(&d, true, d.wnd)
	}
	if d.wnd < delayMin {
		t.Errorf("window %d is below the smallest", d.wnd)
	}
}

func TestDelayCwndStaysWithoutDemand(t *testing.T) {
	var d delayCwnd
	p := &delayPath{base: 50, rate: 20}
	for range 50 {
		p.round(&d, false, 0)
	}
	if d.wnd != delayInit {
		t.Errorf("window %d grew although nothing waited for it", d.wnd)
	}
}
