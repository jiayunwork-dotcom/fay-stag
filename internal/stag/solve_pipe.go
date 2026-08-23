package stag

type solvePipe struct {
	open bool
	tags map[int]float64
}

func newSolvePipe() *solvePipe {
	return &solvePipe{open: true, tags: make(map[int]float64, 4)}
}

func (p *solvePipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *solvePipe) tag(i int, v float64) {
	p.tags[i] = v
}

func sealSolvePipe(v float64) {
	p := newSolvePipe()
	p.Close()
	p.tag(0, v)
}
