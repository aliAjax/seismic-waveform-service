package quality

type Flag uint32

const (
	FlagGap Flag = 1 << iota
	FlagDuplicate
	FlagClipped
	FlagFlatline
	FlagClockDrift
	FlagInvalidRate
)

func (f Flag) Has(v Flag) bool    { return f&v != 0 }
func (f Flag) Add(v Flag) Flag    { return f | v }
func (f Flag) Remove(v Flag) Flag { return f &^ v }
func Severity(f Flag) int {
	score := 0
	for _, v := range []Flag{FlagGap, FlagDuplicate, FlagClipped, FlagFlatline, FlagClockDrift, FlagInvalidRate} {
		if f.Has(v) {
			score++
		}
	}
	return score
}
