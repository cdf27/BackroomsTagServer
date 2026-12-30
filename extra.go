package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
)

// x1,x2,y1,y2,z1,z2
var boxes = makeMap()

func makeMap() (b [][6]float64) {
	add := func(x, z, w, d, h float64) {
		b = append(b, [6]float64{x - w/2, x + w/2, 0, h, z - d/2, z + d/2})
	}
	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			x, z := -28+float64(i)*7, -28+float64(j)*7
			h := func() float64 {
				if rand.Intn(3) == 0 {
					return 2.2
				}
				return 5
			}
			if i > 0 && rand.Intn(5) < 2 {
				add(x, z+3.5, .6, 4.5+float64(rand.Intn(2))*2.5, h())
			}
			if j > 0 && rand.Intn(5) < 2 {
				add(x+3.5, z, 4.5+float64(rand.Intn(2))*2.5, .6, h())
			}
		}
	}
	return
}

func blocked(x, z float64) bool {
	for _, b := range boxes {
		if x+.5 > b[0] && x-.5 < b[1] && z+.5 > b[4] && z-.5 < b[5] {
			return true
		}
	}
	return false
}

func mapH(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(boxes) }

