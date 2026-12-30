package main

import (
	"math"
	"math/rand"
	"time"
)

type chunk struct {
	S  int    `json:"-"`
	ID string `json:"id"`
	D  string `json:"d"`
}

var (
	voice        []chunk
	seq          int
	goalX, goalZ float64
	goalAt       time.Time
)

const n = 217

func cell(v float64) int { return max(0, min(n-1, int(math.Round(v*4))+108)) }

func pt(i int) float64 { return float64(i-108) / 4 }

func wallAt(x, z float64) bool {
	for _, b := range boxes {
		if x+.35 > b[0] && x-.35 < b[1] && z+.35 > b[4] && z-.35 < b[5] {
			return true
		}
	}
	return false
}

// между игроками нет стены
func clear(a, b *P) bool {
	for i := 0; i <= 10; i++ {
		t := float64(i) / 10
		x, y, z := a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t+1, a.Z+(b.Z-a.Z)*t
		for _, w := range boxes {
			if x > w[0] && x < w[1] && y > w[2] && y < w[3] && z > w[4] && z < w[5] {
				return false
			}
		}
	}
	return true
}

// поиск пути по клеткам, чтобы бот обходил стены
func walkBot(b, h *P) {
	tx, tz := h.X, h.Z
	if !b.M {
		if time.Since(goalAt) > 3*time.Second || math.Hypot(goalX-b.X, goalZ-b.Z) < 1.5 {
			best := -1.0
			for i := 0; i < 40; i++ {
				x, z := rand.Float64()*52-26, rand.Float64()*52-26
				if d := math.Hypot(x-h.X, z-h.Z) - math.Hypot(x-b.X, z-b.Z); !wallAt(x, z) && (best == -1 || d > best) {
					best, goalX, goalZ, goalAt = d, x, z, time.Now()
				}
			}
		}
		tx, tz = goalX, goalZ
	}
	start, end := cell(b.X)*n+cell(b.Z), cell(tx)*n+cell(tz)
	// цель прижата к стене: берём свободную клетку с той же стороны
	if wallAt(pt(end/n), pt(end%n)) {
		best := 99.0
		for a := -5; a <= 5; a++ {
			for e := -5; e <= 5; e++ {
				x, z := pt(cell(tx)+a), pt(cell(tz)+e)
				if d := math.Hypot(x-tx, z-tz); d < best && !wallAt(x, z) && clear(&P{X: tx, Z: tz}, &P{X: x, Z: z}) {
					best, end = d, cell(x)*n+cell(z)
				}
			}
		}
	}
	var prev [n * n]int
	prev[end] = end + 1
	q := []int{end}
	for k := 0; k < len(q) && prev[start] == 0; k++ {
		c := q[k]
		x, z := c/n, c%n
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			a, e := x+d[0], z+d[1]
			if a < 0 || e < 0 || a >= n || e >= n {
				continue
			}
			i := a*n + e
			if prev[i] == 0 && (i == start || !wallAt(pt(a), pt(e))) {
				prev[i] = c + 1
				q = append(q, i)
			}
		}
	}
	if start != end && prev[start] != 0 {
		next := prev[start] - 1
		tx, tz = pt(next/n), pt(next%n)
	}
	if prev[start] == 0 {
		return
	}
	dx, dz := tx-b.X, tz-b.Z
	if l := math.Hypot(dx, dz); l > .05 {
		s := math.Min(l, .18)
		if b.U != 0 {
			s = math.Min(l, .09)
		}
		// стена не пускает, даже если путь посчитан неточно
		if x := b.X + dx/l*s; !wallAt(x, b.Z) || wallAt(b.X, b.Z) {
			b.X = x
		}
		if z := b.Z + dz/l*s; !wallAt(b.X, z) || wallAt(b.X, b.Z) {
			b.Z = z
		}
		b.R = math.Atan2(dx, dz)
	}
}
