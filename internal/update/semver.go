package update

import (
	"strconv"
	"strings"
)

// Newer reports whether latest is a newer stable release than current.
// Pre-release tags (containing "-") are never reported as updates.
// Unparseable current versions (e.g. "dev") are treated as 0.0.0 only when
// they are empty; "dev" and other non-numeric builds never report updates.
func Newer(current, latest string) bool {
	cur, curPre, okCur := parse(current)
	lat, latPre, okLat := parse(latest)
	if !okCur || !okLat || latPre {
		return false
	}
	for i := 0; i < 3; i++ {
		if cur[i] != lat[i] {
			return cur[i] < lat[i]
		}
	}
	return curPre // same numbers: a stable release is newer than a pre-release
}

func parse(v string) ([3]int, bool, bool) {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	pre := false
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		pre = v[i] == '-'
		v = v[:i]
	}
	segs := strings.Split(v, ".")
	if len(segs) != 3 {
		return out, false, false
	}
	for i, s := range segs {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			return out, false, false
		}
		out[i] = n
	}
	return out, pre, true
}
