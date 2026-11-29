package srs

const (
	EaseStart = 2.5
	easeMin   = 1.25
	easeMax   = 4.0
	easeUp    = 0.25
	easeDown  = 0.5
)

var steps = [...]int64{30 * 60, 3 * 3600, secondsPerDay, 5 * secondsPerDay}

func interval(reps int, elapsed int64, ease float64) int64 {
	if reps < len(steps) {
		return steps[reps]
	}
	return int64(float64(elapsed) * ease)
}
