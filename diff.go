package jsonpatchx

func (d *Document) LastOps() []Op {
	d.mu.Lock()
	defer d.mu.Unlock()
	return CloneOps(d.lastOps)
}

func (d *Document) Diff() []Op {
	d.mu.Lock()
	defer d.mu.Unlock()
	// Return an isolated copy so callers may freely mutate elements (e.g.
	// repainting a Path for editor highlighting) without corrupting the
	// document's internal op table. Diff/Replay in the same process must
	// observe the original history, not a display-tainted one.
	return CloneOps(d.lastOps)
}
