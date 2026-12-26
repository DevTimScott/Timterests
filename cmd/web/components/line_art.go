package components

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"strings"
)

const (
	artWidth  = 400.0
	artHeight = 225.0
)

// lineArtShapes draws the kind of cover picked by number, always the same shapes for the same seed.
func lineArtShapes(seed string, number int) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(seed))
	sum := h.Sum64()
	r := rand.New(rand.NewPCG(sum, sum)) //nolint:gosec // decoration, not security

	drawings := []func(*strings.Builder, *rand.Rand){drawNetwork, drawMatrix, drawOrbits, drawLayers, drawWaves}

	var b strings.Builder
	drawings[number%len(drawings)](&b, r)

	return b.String()
}

// drawLine adds a straight line.
func drawLine(b *strings.Builder, x1, y1, x2, y2 float64, class string) {
	fmt.Fprintf(b, `<path class="%s" d="M%.1f %.1fL%.1f %.1f"/>`, class, x1, y1, x2, y2)
}

// drawNetwork links columns of nodes from left to right, like messages passing between agents.
func drawNetwork(b *strings.Builder, r *rand.Rand) {
	var previous [][2]float64

	for column, count := range []int{1, 3, 5, 4, 2} {
		nodes := make([][2]float64, count)

		for i := range nodes {
			spread := 140 / float64(count)
			nodes[i] = [2]float64{
				52 + float64(column)*74 + (r.Float64()-0.5)*16,
				artHeight/2 + (float64(i)-float64(count-1)/2)*spread + (r.Float64()-0.5)*10,
			}

			nearest := i * len(previous) / count
			for j := nearest; j < min(nearest+2, len(previous)); j++ {
				drawLine(b, previous[j][0], previous[j][1], nodes[i][0], nodes[i][1], "art-soft")
			}
		}

		for _, node := range nodes {
			class := "art-dot"
			if column == 0 || r.IntN(4) == 0 {
				class = "art-dot art-accent"
			}

			fmt.Fprintf(b, `<circle class="%s" cx="%.1f" cy="%.1f" r="4"/>`, class, node[0], node[1])
		}

		previous = nodes
	}
}

// drawOrbits sets tilted ellipses around one centre, each carrying a small dot.
func drawOrbits(b *strings.Builder, r *rand.Rand) {
	cx, cy := artWidth/2, artHeight/2

	drawLine(b, 0, cy, artWidth, cy, "art-faint")
	drawLine(b, cx, 0, cx, artHeight, "art-faint")

	tilt := r.Float64()*30 - 15

	for i := range 5 {
		rx, ry := 30+float64(i)*18, 14+float64(i)*11
		angle := tilt + float64(i)*(3+r.Float64()*3)
		at := r.Float64() * 2 * math.Pi

		fmt.Fprintf(b, `<g transform="rotate(%.1f %.1f %.1f)">`, angle, cx, cy)
		fmt.Fprintf(b, `<ellipse class="art-soft" cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f"/>`, cx, cy, rx, ry)
		fmt.Fprintf(b, `<circle class="art-dot art-accent" cx="%.1f" cy="%.1f" r="3.5"/></g>`,
			cx+math.Cos(at)*rx, cy+math.Sin(at)*ry)
	}

	fmt.Fprintf(b, `<circle class="art-dot" cx="%.1f" cy="%.1f" r="7"/>`, cx, cy)
}

// drawMatrix fills a grid with dots and runs of plus and minus marks, like a diff.
func drawMatrix(b *strings.Builder, r *rand.Rand) {
	for row := range 8 {
		start, end := r.IntN(12), 10+r.IntN(12)

		for col := range 22 {
			x, y := 32+float64(col)*16, 46+float64(row)*19

			switch {
			case col < start || col > end || r.IntN(4) == 0:
				fmt.Fprintf(b, `<circle class="art-dot art-dim" cx="%.1f" cy="%.1f" r="1.2"/>`, x, y)
			case r.IntN(3) == 0:
				drawLine(b, x-4, y, x+4, y, "art-line")
			default:
				drawLine(b, x-4, y, x+4, y, "art-line art-accent")
				drawLine(b, x, y-4, x, y+4, "art-line art-accent")
			}
		}
	}
}

// drawWaves stacks lines that swell in the middle, like a signal trace.
func drawWaves(b *strings.Builder, r *rand.Rand) {
	phase, pitch := r.Float64()*6, 0.03+r.Float64()*0.03
	centre := 140 + r.Float64()*120
	marked := 3 + r.IntN(8)

	for i := range 14 {
		class := "art-soft"
		if i == marked {
			class = "art-line art-accent"
		}

		fmt.Fprintf(b, `<path class="%s" d="M`, class)

		for x := 0.0; x <= artWidth; x += 8 {
			offset := (x - centre) / 75
			swell := math.Exp(-offset * offset)
			y := 62 + float64(i)*9 - swell*(16+10*math.Sin(x*pitch*3+phase+float64(i)*0.7))

			fmt.Fprintf(b, "%.1f %.1f ", x, y)
		}

		b.WriteString(`"/>`)
	}
}

// drawLayers stacks flat tiles above each other, like the parts of a system.
func drawLayers(b *strings.Builder, r *rand.Rand) {
	cx, layers := artWidth/2, 4+r.IntN(2)
	marked := r.IntN(layers)
	gap := 95 / float64(layers)

	for i := range layers {
		class := "art-tile"
		if i == marked {
			class = "art-tile art-accent"
		}

		y := 154 - float64(i)*gap
		half := 95 + r.Float64()*25

		fmt.Fprintf(b, `<path class="%s" d="M%.1f %.1fL%.1f %.1fL%.1f %.1fL%.1f %.1fZ"/>`,
			class, cx, y-half*0.3, cx+half, y, cx, y+half*0.3, cx-half, y)
	}
}
