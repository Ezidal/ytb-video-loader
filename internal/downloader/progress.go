package downloader

import (
	"fmt"
	"io"
	"time"
)

type progressWriter struct {
	dst       io.Writer
	log       io.Writer
	total     int64
	interval  time.Duration
	started   time.Time
	lastPrint time.Time
	written   int64
}

func newProgressWriter(dst io.Writer, total int64, log io.Writer, interval time.Duration) *progressWriter {
	return &progressWriter{
		dst:      dst,
		log:      log,
		total:    total,
		interval: interval,
		started:  time.Now(),
	}
}

func (p *progressWriter) Write(chunk []byte) (int, error) {
	n, err := p.dst.Write(chunk)
	if n > 0 {
		p.written += int64(n)
		p.print(false)
	}
	return n, err
}

func (p *progressWriter) finish() {
	p.print(true)
}

func (p *progressWriter) print(force bool) {
	now := time.Now()
	if !force && !p.lastPrint.IsZero() && now.Sub(p.lastPrint) < p.interval {
		return
	}
	p.lastPrint = now

	elapsed := now.Sub(p.started).Seconds()
	if elapsed <= 0 {
		elapsed = 0.001
	}

	speed := float64(p.written) / elapsed
	if p.total > 0 {
		percent := float64(p.written) / float64(p.total) * 100
		fmt.Fprintf(
			p.log,
			"Progress: %6.2f%% (%s / %s) | %s/s\n",
			percent,
			humanBytes(p.written),
			humanBytes(p.total),
			humanBytes(int64(speed)),
		)
		return
	}

	fmt.Fprintf(
		p.log,
		"Progress: %s downloaded | %s/s\n",
		humanBytes(p.written),
		humanBytes(int64(speed)),
	)
}
