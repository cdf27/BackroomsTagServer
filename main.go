package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"runtime"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

//go:embed three.min.js
var three []byte

type P struct {
	ID   string  `json:"id"`
	N    string  `json:"n"`
	K    int     `json:"k"`
	W    bool    `json:"w"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Z    float64 `json:"z"`
	R    float64 `json:"r"`
	M    bool    `json:"m"`
	H    [6]float64 `json:"h"`
	A    int        `json:"a"`
	L    float64    `json:"l"`
	Q    bool       `json:"q"`
	shield time.Time
	U       int    `json:"u"`
	G       string `json:"g"`
	lost    [2]time.Time
	holdEnd time.Time
	fight   int `json:"-"`
	halfEnd time.Time
	seen time.Time
	safe time.Time
}

var (
	mu    sync.Mutex
	ps    = map[string]*P{}
	allAt time.Time
)

func dist(a, b *P) float64 {
	return math.Sqrt((a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y) + (a.Z-b.Z)*(a.Z-b.Z))
}

func pick() {
	var all, want []*P
	for _, p := range ps {
		p.M, p.G = false, ""
		if p.Q {
			continue
		}
		all = append(all, p)
		if p.W {
			want = append(want, p)
		}
	}
	if len(want) > 0 {
		all = want
	}
	if len(all) == 0 {
		return
	}
	m := all[rand.Intn(len(all))]
	m.M = true
	m.safe = time.Now().Add(3 * time.Second)
}

func tick() {
	for range time.Tick(50 * time.Millisecond) {
		mu.Lock()
		now := time.Now()
		for key := range rooms {
		enter(key)
		humans := 0
		for id, p := range ps {
			if id != "bot" {
				if now.Sub(p.seen) > 4*time.Second {
					delete(ps, id)
				} else {
					humans++
				}
			}
		}
		if humans != 1 {
			delete(ps, "bot")
		} else if ps["bot"] == nil {
			ps["bot"] = &P{ID: "bot", N: "Бот", K: 0x2f6fb5, A: 5, X: 10.5, Z: 10.5, H: [6]float64{-.8, .3, .4, .8, .3, .4}}
		}
		if b := ps["bot"]; b != nil {
			for id, h := range ps {
				if id == "bot" || h.Q || b.G != "" || b.U >= 3 || (b.M && h.U&4 != 0) || (b.M && now.Before(b.safe)) {
					continue
				}
				walkBot(b, h)
				break
			}
		}
		play(now)
		leave()
		if len(ps) == 0 {
			delete(rooms, key)
		}
		}
		mu.Unlock()
	}
}

func syncH(w http.ResponseWriter, r *http.Request) {
	var in struct {
		P
		V string `json:"v"`
		S int    `json:"s"`
		C string `json:"c"`
		O string `json:"o"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 200000)).Decode(&in) != nil || in.ID == "" || in.ID == "bot" {
		http.Error(w, "bad", 400)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if !enter(in.O) {
		http.Error(w, "full", 503)
		return
	}
	defer leave()
	p := ps[in.ID]
	if p == nil {
		if len(ps) > 16 {
			http.Error(w, "full", 503)
			return
		}
		p = &P{ID: in.ID}
		ps[in.ID] = p
	}
	p.N, p.K, p.W, p.X, p.Y, p.Z, p.R, p.seen = in.N, in.K, in.W, in.X, in.Y, in.Z, in.R, time.Now()
	p.H, p.A, p.L, p.Q = in.H, in.A, in.L, in.Q
	if p.Q {
		p.M = false
		p.shield = time.Now().Add(2 * time.Second)
	}
	list := []*P{}
	for _, q := range ps {
		list = append(list, q)
	}
	if in.V != "" && len(in.V) < 90000 {
		seq++
		voice = append(voice, chunk{seq, in.ID, in.V})
		if len(voice) > 200 {
			voice = voice[len(voice)-200:]
		}
	}
	act(p, in.C, time.Now())
	out := []chunk{}
	for _, c := range voice {
		if in.S >= 0 && c.S > in.S && c.ID != in.ID {
			out = append(out, c)
		}
	}
	json.NewEncoder(w).Encode(map[string]any{"p": list, "v": out, "gf": cur.got, "f": p.fight, "s": seq})
}

func main() {
	// .exe открывает постоянный сервер, server.txt рядом может заменить адрес
	if runtime.GOOS == "windows" {
		url := "https://backroomstagserver.onrender.com"
		if self, e := os.Executable(); e == nil {
			if t, e := os.ReadFile(filepath.Join(filepath.Dir(self), "server.txt")); e == nil && strings.HasPrefix(strings.TrimSpace(string(t)), "http") {
				url = strings.TrimSpace(string(t))
			}
		}
		window(url)
		return
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	http.HandleFunc("/three.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Write(three)
	})
	http.HandleFunc("/s", syncH)
	http.HandleFunc("/map", mapH)
	http.HandleFunc("/link", linkH)
	var l net.Listener
	var err error
	if env := os.Getenv("PORT"); env != "" {
		if l, err = net.Listen("tcp", ":"+env); err != nil {
			panic(err)
		}
	}
	// берём только порт, на котором никто не отвечает (Steam любит 8080)
	for p := 47821; l == nil && p < 47841; p++ {
		if c, e := net.DialTimeout("tcp", fmt.Sprintf("localhost:%d", p), 200*time.Millisecond); e == nil {
			c.Close()
			continue
		}
		if l, err = net.Listen("tcp", fmt.Sprintf(":%d", p)); err == nil {
			break
		}
	}
	if l == nil {
		panic("нет свободного порта")
	}
	port := l.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://localhost:%d", port)
	fmt.Println("Monkey Ape запущен. Не закрывай это окно!\nТы:", url)
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil && !n.IP.IsLinkLocalUnicast() {
			fmt.Printf("Друзьям: http://%s:%d\n", n.IP, port)
		}
	}
	go tick()
	if runtime.GOOS == "windows" {
		go window(url)
		go watch()
	}
	http.Serve(l, nil)
}
