package main

type room struct {
	ps    map[string]*P
	voice []chunk
	got   int
}

var (
	rooms = map[string]*room{}
	cur   *room
)

// подставляет комнату в общие переменные (вызывать под mu)
func enter(key string) bool {
	r := rooms[key]
	if r == nil {
		if len(rooms) >= 50 {
			return false
		}
		r = &room{ps: map[string]*P{}}
		rooms[key] = r
	}
	cur, ps, voice = r, r.ps, r.voice
	return true
}

func leave() { cur.voice = voice }
