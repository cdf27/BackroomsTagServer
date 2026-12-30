package main

import (
	"math"
	"math/rand"
	"time"
)


// U: биты оторванных рук, G: id монстра, который держит игрока
func play(now time.Time) {
	monsters, monkeys := 0, 0
	for _, p := range ps {
		if p.Q {
			p.G = ""
			continue
		}
		if p.U&4 != 0 && now.After(p.halfEnd) {
			p.U, p.shield = 3, now.Add(3*time.Second)
		}
		if p.M {
			monsters++
		} else {
			monkeys++
		}
	}
	for _, b := range ps {
		if b.G == "" {
			continue
		}
		a := ps[b.G]
		if a == nil || !a.M || a.Q || b.M {
			b.G = ""
			continue
		}
		if b.ID == "bot" {
			b.X, b.Y, b.Z = a.X+math.Sin(a.R)*.9, a.Y+.6, a.Z+math.Cos(a.R)*.9
		}
		if now.After(b.holdEnd) {
			if b.G == "bot" { // бот решает сам
				if b.U&3 == 3 {
					tear(b, 4, now)
				} else {
					i := rand.Intn(2)
					if b.U&(1<<i) != 0 {
						i = 1 - i
					}
					tear(b, 1<<i, now)
				}
			}
			if b.G != "" {
				release(b, now)
			}
		}
	}
	for id, p := range ps {
		for i, s := range gifts {
			if id != "bot" && !p.M && !p.Q && p.G == "" && math.Hypot(p.X-s[0], p.Z-s[1]) < 1.3 {
				cur.got |= 1 << i
			}
		}
	}
	if cur.got == 255 { // все подарки собраны: новый раунд
		cur.got = 0
		for _, p := range ps {
			p.U, p.G = 0, ""
		}
		pick()
	}
	if monsters+monkeys < 2 {
		return
	}
	if monsters == 0 {
		pick()
		return
	}
	for _, a := range ps {
		if a.ID != "bot" || !a.M || a.Q || now.Before(a.safe) {
			continue
		}
		for _, b := range ps {
			if !b.M && !b.Q && b.G == "" && b.U&4 == 0 && !now.Before(b.shield) && dist(a, b) < 1.5 && clear(a, b) {
				b.G, b.holdEnd, b.fight = a.ID, now.Add(4*time.Second), 0
				a.safe = now.Add(3 * time.Second)
				break
			}
		}
	}
}

var gifts = [8][2]float64{{-24.5, -24.5}, {24.5, -24.5}, {-24.5, 24.5}, {24.5, 24.5}, {-3.5, -17.5}, {17.5, 3.5}, {-17.5, 3.5}, {3.5, 17.5}}

func tear(b *P, bit int, now time.Time) {
	if bit == 4 {
		b.U, b.halfEnd = 7, now.Add(5*time.Second)
		release(b, now)
		return
	}
	i := bit - 1
	b.U |= bit
	b.lost[i] = now.Add(15 * time.Second)
}

func release(b *P, now time.Time) {
	if a := ps[b.G]; a != nil {
		a.safe = now.Add(2 * time.Second)
		if b.ID == "bot" {
			b.X, b.Y, b.Z = a.X, a.Y, a.Z
		}
	}
	b.G, b.shield = "", now.Add(3*time.Second)
}

// команды монстра-игрока: a взять, o/p лапы, t пополам, g отпустить
func act(a *P, c string, now time.Time) {
	if c == "r" { // заново: всем вернуть лапы
		for _, p := range ps {
			p.U, p.G, p.shield = 0, "", now.Add(3*time.Second)
		}
		return
	}
	if c == "k" && a.G != "" && !a.M {
		a.fight++
		if a.fight >= 5 {
			h := ps[a.G]
			release(a, now)
			if h != nil {
				h.safe = now.Add(4 * time.Second)
			}
			a.fight = 0
		}
		return
	}
	if !a.M || a.Q || c == "" {
		return
	}
	var v *P
	for _, b := range ps {
		if b.G == a.ID {
			v = b
		}
	}
	if v == nil {
		for _, b := range ps {
			if c == "a" && !b.M && !b.Q && b.G == "" && b.U&4 == 0 && !now.Before(b.shield) && dist(a, b) < 2.5 && clear(a, b) {
				b.G, b.holdEnd, b.fight = a.ID, now.Add(24*time.Hour), 0
				return
			}
		}
		return
	}
	switch c {
	case "o":
		tear(v, 1, now)
	case "p":
		tear(v, 2, now)
	case "t":
		tear(v, 4, now)
	case "g":
		release(v, now)
	}
}
