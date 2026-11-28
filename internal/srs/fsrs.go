package srs

import "math"

type Grade int

const (
	Again Grade = 1
	Hard  Grade = 2
	Good  Grade = 3
	Easy  Grade = 4
)

const (
	decay        = -0.5
	secondsInDay = 86400
	roundScale   = 1e4
)

var factor = math.Pow(0.9, 1/decay) - 1

type Params struct {
	Weights          [19]float64 `json:"weights"`
	RequestRetention float64     `json:"request_retention"`
	MaximumInterval  int         `json:"maximum_interval"`
}

var DefaultParams = Params{
	Weights: [19]float64{
		0.40255, 1.18385, 3.173, 15.69105, 7.1949, 0.5345, 1.4604, 0.0046, 1.54575,
		0.1192, 1.01925, 1.9395, 0.11, 0.29605, 2.2698, 0.2315, 2.9898, 0.51655,
		0.6621,
	},
	RequestRetention: 0.9,
	MaximumInterval:  36500,
}

type Memory struct {
	Stability  float64
	Difficulty float64
}

func ElapsedDays(lastReview, at int64) int {
	if at <= lastReview {
		return 0
	}
	return int((at - lastReview) / secondsInDay)
}

func (p Params) First(g Grade) (Memory, int) {
	mem, ivl := p.first(g)
	return rounded(mem), ivl
}

func (p Params) Next(m Memory, elapsedDays int, g Grade) (Memory, int) {
	mem, ivl := p.next(m, elapsedDays, g)
	return rounded(mem), ivl
}

func (p Params) first(g Grade) (Memory, int) {
	var states [4]Memory
	for i := range states {
		grade := Grade(i + 1)
		states[i] = Memory{Stability: p.initStability(grade), Difficulty: p.initDifficulty(grade)}
	}
	return states[g-1], p.intervals(states)[g-1]
}

func (p Params) next(m Memory, elapsedDays int, g Grade) (Memory, int) {
	r := forgettingCurve(float64(elapsedDays), m.Stability)
	var states [4]Memory
	for i := range states {
		grade := Grade(i + 1)
		states[i].Difficulty = p.nextDifficulty(m.Difficulty, grade)
		if grade == Again {
			states[i].Stability = math.Min(m.Stability, p.forgetStability(m.Difficulty, m.Stability, r))
			continue
		}
		states[i].Stability = p.recallStability(m.Difficulty, m.Stability, r, grade)
	}
	return states[g-1], p.intervals(states)[g-1]
}

func (p Params) intervals(states [4]Memory) [4]int {
	again := p.interval(states[0].Stability)
	hard := p.interval(states[1].Stability)
	good := p.interval(states[2].Stability)
	easy := p.interval(states[3].Stability)

	again = math.Min(again, hard)
	hard = math.Max(hard, again+1)
	good = math.Max(good, hard+1)
	easy = math.Max(easy, good+1)
	return [4]int{int(again), int(hard), int(good), int(easy)}
}

func (p Params) interval(stability float64) float64 {
	ivl := stability / factor * (math.Pow(p.RequestRetention, 1/decay) - 1)
	return math.Max(math.Min(math.Round(ivl), float64(p.MaximumInterval)), 1)
}

func forgettingCurve(elapsedDays, stability float64) float64 {
	return math.Pow(1+factor*elapsedDays/stability, decay)
}

func (p Params) initStability(g Grade) float64 {
	return math.Max(p.Weights[g-1], 0.1)
}

func (p Params) initDifficulty(g Grade) float64 {
	return clampDifficulty(p.Weights[4] - math.Exp(p.Weights[5]*float64(g-1)) + 1)
}

func (p Params) nextDifficulty(d float64, g Grade) float64 {
	delta := -p.Weights[6] * float64(g-3)
	next := d + (10-d)*delta/9
	return clampDifficulty(p.Weights[7]*p.initDifficulty(Easy) + (1-p.Weights[7])*next)
}

func (p Params) recallStability(d, s, r float64, g Grade) float64 {
	hardPenalty, easyBonus := 1.0, 1.0
	if g == Hard {
		hardPenalty = p.Weights[15]
	}
	if g == Easy {
		easyBonus = p.Weights[16]
	}
	return s * (1 + math.Exp(p.Weights[8])*(11-d)*math.Pow(s, -p.Weights[9])*
		(math.Exp((1-r)*p.Weights[10])-1)*hardPenalty*easyBonus)
}

func (p Params) forgetStability(d, s, r float64) float64 {
	return p.Weights[11] * math.Pow(d, -p.Weights[12]) * (math.Pow(s+1, p.Weights[13]) - 1) *
		math.Exp((1-r)*p.Weights[14])
}

func clampDifficulty(d float64) float64 {
	return math.Min(math.Max(d, 1), 10)
}

func rounded(m Memory) Memory {
	return Memory{
		Stability:  math.Round(m.Stability*roundScale) / roundScale,
		Difficulty: math.Round(m.Difficulty*roundScale) / roundScale,
	}
}
