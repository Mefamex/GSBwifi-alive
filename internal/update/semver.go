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
	if strings.Contains(latest, "-dirty") || strings.Contains(latest, "+") {
		return false
	}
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
		if v[i] == '-' && !isGitDescribeSuffix(v[i+1:]) {
			pre = true
		}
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

// isGitDescribeSuffix reports whether suffix (after the first '-') is a
// `git describe --tags --dirty` post-release suffix such as "4-gb5ef9d7",
// "18-g6f18854-dirty", or "dirty". Those builds are at or ahead of the base
// tag, not pre-releases behind it.
func isGitDescribeSuffix(suffix string) bool {
	if suffix == "dirty" {
		return true
	}
	trimmed := strings.TrimSuffix(suffix, "-dirty")
	countStr, rest, ok := strings.Cut(trimmed, "-g")
	if !ok || countStr == "" || len(rest) < 4 {
		return false
	}
	if n, err := strconv.Atoi(countStr); err != nil || n < 0 {
		return false
	}
	for _, r := range rest {
		isHex := (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}
