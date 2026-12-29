// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"

	"github.com/glebvmx/rattle-rnd/benchmark/study016/internal/stats"
)

const (
	ink        = "#17283f"
	muted      = "#50647d"
	baseColor  = "#536b91"
	finalColor = "#00776d"
)

type chart struct{ strings.Builder }

func canvas(title, subtitle string, height int) *chart {
	c := new(chart)
	fmt.Fprintf(c, `<svg xmlns="http://www.w3.org/2000/svg" width="1100" height="%d" viewBox="0 0 1100 %d" role="img">
<title>%s</title><desc>%s</desc>
<rect width="100%%" height="100%%" fill="#f3f6fa"/>
<g font-family="DejaVu Sans, sans-serif" font-size="14" style="font-variant-numeric:tabular-nums">
`, height, height, html.EscapeString(title), html.EscapeString(subtitle))
	c.text(30, 42, 26, ink, title)
	c.text(30, 73, 15, muted, subtitle)
	return c
}

func (c *chart) text(x, y, size int, color, value string) {
	fmt.Fprintf(c, `<text x="%d" y="%d" font-size="%d" fill="%s">%s</text>
`, x, y, size, color, html.EscapeString(value))
}
func (c *chart) rect(x, y, w, h int, color string) {
	fmt.Fprintf(c, `<rect x="%d" y="%d" width="%d" height="%d" rx="3" fill="%s"/>
`, x, y, w, h, color)
}
func (c *chart) finish() []byte { return []byte(c.String() + "</g></svg>\n") }

func (s *study) performanceChart() []byte {
	c := canvas("LZ4 Block  /  1 MiB · Normal", "Median decoded MiB/s · 30 process averages · each workload uses its own scale from zero", 1000)
	colors := []string{baseColor, finalColor, "#ae5e30", "#2875b3", "#8467a3", "#9c4771"}
	for i, kind := range kinds {
		x, y := 25+530*(i%2), 96+224*(i/2)
		c.rect(x, y, 518, 211, "white")
		c.text(x+14, y+26, 18, ink, kind)
		var peak float64
		var values []float64
		for _, d := range decoders {
			value := s.rates[cell{d.phase, d.id, "normal", block{kind, mib}}].Mid
			values = append(values, value)
			peak = max(peak, value)
		}
		for j, value := range values {
			line := y + 52 + 27*j
			c.text(x+14, line, 14, ink, decoders[j].label)
			w := int(math.Round(value / peak * 276))
			c.rect(x+155, line-12, w, 14, colors[j])
			c.text(x+164+w, line, 14, ink, fmt.Sprintf("%.0f", value))
		}
	}
	return c.finish()
}

func speedupChart(chosen map[string]series) []byte {
	c := canvas("Rattle speedup  /  baseline latency ÷ candidate latency", "Median of paired ratios · teal ≥ 1.05× · amber < 1.00× · red < 0.95× · see pairs.csv for individual intervals", 860)
	for i, mode := range modes {
		p := chosen[mode]
		y := 104 + i*377
		c.rect(25, y, 1050, 358, "white")
		c.text(40, y+30, 18, ink, fmt.Sprintf("%s · %d pairs", mode, len(p.cells[block{"json", mib}])))
		for j, size := range []string{"64 B", "1 KiB", "4 KiB", "64 KiB", "1 MiB", "16 MiB"} {
			x := 222 + j*140
			c.text(x+38, y+30, 15, ink, size)
			for k, kind := range kinds {
				l := y + 44 + 38*k
				if j == 0 {
					c.text(40, l+23, 15, ink, kind)
				}
				ratio := stats.PairedCI(p.cells[block{kind, sizes[j]}].ratios()).Mid
				fill, label := "#ecf0f5", ink
				switch {
				case ratio < .95:
					fill, label = "#a7343c", "white"
				case ratio < 1:
					fill = "#fce3bd"
				case ratio >= 1.5:
					fill, label = finalColor, "white"
				case ratio >= 1.05:
					fill = "#bde6db"
				}
				c.rect(x, l, 136, 34, fill)
				c.text(x+34, l+23, 16, label, fmt.Sprintf("%.3f×", ratio))
			}
		}
	}
	return c.finish()
}

func (c *chart) legend() {
	for i, name := range []string{"Rattle 0.1.5", "Rattle candidate"} {
		x := 30 + i*180
		c.rect(x, 93, 23, 12, []string{baseColor, finalColor}[i])
		c.text(x+32, 105, 15, ink, name)
	}
}

func (s *study) sweepChart() []byte {
	c := canvas("Single-match sweep  /  Normal", "Decoded MiB/s by distance in bytes · 128 literal history bytes + one match + 5 final literals · scales start at zero", 1070)
	c.legend()
	for i, length := range lengths {
		y := 124 + 188*i
		c.rect(25, y, 1050, 177, "white")
		c.text(40, y+24, 16, ink, fmt.Sprintf("%d byte match", length))
		var peak float64
		for _, phase := range phases {
			for d := 1; d <= 128; d++ {
				peak = max(peak, s.sweep[point{phase, d, length}])
			}
		}
		c.text(40, y+45, 13, muted, fmt.Sprintf("%.0f", peak))
		c.text(40, y+148, 13, muted, "0")
		for _, d := range []int{1, 16, 32, 48, 56, 64, 80, 96, 112, 128} {
			x := 107 + (d-1)*935/127
			col := "#dee6ef"
			if d == 56 {
				col = "#d28b39"
			}
			c.rect(x, y+33, 2, 110, col)
			c.text(x-8, y+164, 13, muted, strconv.Itoa(d))
		}
		for j, phase := range phases {
			fmt.Fprintf(c, `<polyline fill="none" stroke="%s" stroke-width="2.25" stroke-linejoin="round" points="`, []string{baseColor, finalColor}[j])
			for d := 1; d <= 128; d++ {
				fmt.Fprintf(c, "%d,%.2f ", 107+(d-1)*935/127, float64(y+143)-110*s.sweep[point{phase, d, length}]/peak)
			}
			c.WriteString("\"/>\n")
		}
	}
	return c.finish()
}

func (s *study) pmuChart() []byte {
	c := canvas("Rattle CPU events  /  1 MiB · Normal", "User-space process counts per decoded byte · 3 runs per event group · separate scales from zero · CPU "+s.pmuCPU, 724)
	c.legend()
	for i, event := range []string{"cycles", "ls_bad_status2.stli_other", "instructions", "branch-misses"} {
		x, y := 25+530*(i%2), 124+294*(i/2)
		c.rect(x, y, 518, 282, "white")
		c.text(x+14, y+28, 17, ink, event+" / B")
		var peak float64
		for _, phase := range phases {
			for _, kind := range primary {
				n, _ := strconv.ParseFloat(s.counters[counter{phase, kind, event}], 64)
				peak = max(peak, n)
			}
		}
		for k, kind := range primary {
			line := y + 56 + k*60
			c.text(x+14, line+12, 14, ink, kind)
			for j, phase := range phases {
				label := s.counters[counter{phase, kind, event}]
				if n, err := strconv.ParseFloat(label, 64); err == nil {
					if peak > 0 {
						c.rect(x+114, line-11+21*j, int(math.Round(286*n/peak)), 13, []string{baseColor, finalColor}[j])
					}
					label = fmt.Sprintf("%.4g", n)
				}
				c.text(x+410, line+21*j, 14, ink, label)
			}
		}
	}
	return c.finish()
}
