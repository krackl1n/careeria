package submission

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

type Metrics struct {
	executionTimeMS  int64
	hasExecutionTime bool
	peakMemoryBytes  int64
	hasPeakMemory    bool
}

func NewMetrics(executionTimeMS, peakMemoryBytes *int64) (Metrics, error) {
	var m Metrics
	if executionTimeMS != nil {
		if *executionTimeMS < 0 {
			return Metrics{}, fmt.Errorf("%w: execution time cannot be negative", domain.ErrInvalid)
		}
		m.executionTimeMS = *executionTimeMS
		m.hasExecutionTime = true
	}
	if peakMemoryBytes != nil {
		if *peakMemoryBytes < 0 {
			return Metrics{}, fmt.Errorf("%w: peak memory cannot be negative", domain.ErrInvalid)
		}
		m.peakMemoryBytes = *peakMemoryBytes
		m.hasPeakMemory = true
	}
	return m, nil
}

func (m Metrics) ExecutionTimeMS() (int64, bool) { return m.executionTimeMS, m.hasExecutionTime }
func (m Metrics) PeakMemoryBytes() (int64, bool) { return m.peakMemoryBytes, m.hasPeakMemory }
