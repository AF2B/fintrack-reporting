package typeset

// Occupy takes every slot, as many long documents at once would.
func (c *Compiler) Occupy() {
	for range cap(c.slots) {
		c.slots <- struct{}{}
	}
}
