package grading

type Kind string

const (
	StrictAuto       Kind = "STRICT_AUTO"
	Weighted         Kind = "WEIGHTED"
	LiveCodingRubric Kind = "LIVE_CODING_RUBRIC"
)

func (v Kind) Valid() bool {
	switch v {
	case StrictAuto, Weighted, LiveCodingRubric:
		return true
	default:
		return false
	}
}
