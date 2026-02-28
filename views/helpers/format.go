package helpers

import (
	"fmt"
	"math"
	"time"
)

func FormatRp(n int64) string {
	if n < 0 {
		return "-Rp " + formatThousands(uint64(-n))
	}
	return "Rp " + formatThousands(uint64(n))
}

func FormatRpShort(n int64) string {
	abs := math.Abs(float64(n))
	switch {
	case abs >= 1_000_000:
		return fmt.Sprintf("%.1fM", abs/1_000_000)
	case abs >= 1_000:
		return fmt.Sprintf("%.0fK", abs/1_000)
	default:
		return formatThousands(uint64(abs))
	}
}

func FormatDate(t time.Time) string {
	return t.Format("2 Jan")
}

func FormatDateInput(t time.Time) string {
	return t.Format("2006-01-02")
}

func FormatMonth(month string) string {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}
	return t.Format("January 2006")
}

func formatThousands(n uint64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var result []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, '.')
		}
		result = append(result, byte(c))
	}
	return string(result)
}
