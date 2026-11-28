package srs

import (
	"hash/fnv"
	"strconv"
)

const (
	fuzzFrom    = 3
	fuzzPercent = 5
)

func FuzzSeed(user string, wordID int64, direction string, reps int) string {
	return user + ":" + strconv.FormatInt(wordID, 10) + ":" + direction + ":" + strconv.Itoa(reps)
}

func Fuzz(interval int, seed string, maxInterval int) int {
	if interval < fuzzFrom {
		return interval
	}
	delta := max(1, interval*fuzzPercent/100)
	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))
	offset := int(h.Sum32()%uint32(2*delta+1)) - delta //nolint:gosec // delta is a few percent of an interval of days
	return min(max(1, interval+offset), maxInterval)
}
