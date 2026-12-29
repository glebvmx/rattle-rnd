// SPDX-License-Identifier: Apache-2.0

// Package stats implements the paired design shared by the two LZ4 studies.
package stats

import (
	"math"
	"math/rand"
	"slices"
)

type Interval struct{ Mid, Lo, Hi float64 }

func (i Interval) Crosses(floor float64) bool { return i.Lo <= floor && floor <= i.Hi }

// Quantile interpolates the two observations around index (n-1)*p.
func Quantile(sorted []float64, p float64) float64 {
	x := float64(len(sorted)-1) * p
	k := int(x)
	return sorted[k] + (x-float64(k))*(sorted[int(math.Ceil(x))]-sorted[k])
}

func Median(v []float64) float64 {
	slices.Sort(v)
	return (v[(len(v)-1)/2] + v[len(v)/2]) / 2
}

// The innermost symmetric order statistics with >= 95% binomial coverage.
// Ranks count from one. Only 30 and 30+30 pairs are part of the protocol.
func Ranks(n int) (int, int) {
	if n == 30 {
		return 10, 21
	}
	return 22, 39
}

func PairedCI(values []float64) Interval {
	sorted := slices.Clone(values)
	lo, hi := Ranks(len(values))
	mid := Median(sorted)
	return Interval{mid, sorted[lo-1], sorted[hi-1]}
}

// Geometric resamples intact A/B pairs within each cell. Each cell has
// equal weight, independent of its decoded byte count and iteration count.
func Geometric(cells [][]float64) Interval {
	rng := rand.New(rand.NewSource(5900))
	var observed float64
	for _, cell := range cells {
		observed += math.Log(Median(slices.Clone(cell)))
	}
	scratch := make([]float64, len(cells[0]))
	draws := make([]float64, 10000)
	for i := range draws {
		sum := 0.0
		for _, cell := range cells {
			for j := range scratch {
				scratch[j] = cell[rng.Intn(len(cell))]
			}
			sum += math.Log(Median(scratch))
		}
		draws[i] = math.Exp(sum / float64(len(cells)))
	}
	slices.Sort(draws)
	return Interval{math.Exp(observed / float64(len(cells))), Quantile(draws, .025), Quantile(draws, .975)}
}

type Decision struct {
	Geo     Interval
	Worst   float64
	Pending int
	Status  string
}

// Evaluate takes aligned 30 or 60 observations per cell, in a stable cell order.
func Evaluate(groups [][]float64) Decision {
	d := Decision{Worst: math.Inf(1)}
	for _, ratios := range groups {
		ci := PairedCI(ratios)
		d.Worst = min(d.Worst, ci.Mid)
		if ci.Crosses(.95) {
			d.Pending++
		}
	}
	d.Geo = Geometric(groups)
	d.Status = "pass"
	if len(groups[0]) == 30 && (d.Pending > 0 || d.Geo.Crosses(.98)) {
		d.Status = "repeat"
	} else if d.Worst < .95 || d.Geo.Mid < .98 {
		d.Status = "fail"
	}
	return d
}
