package strftime_test

import (
	"testing"
	"time"

	"github.com/ncruces/go-strftime"
)

const benchfmt = `%A %a %B %b %d %H %I %M %m %p %S %Y %y %Z`

func BenchmarkFormat(b *testing.B) {
	var t time.Time
	for i := 0; i < b.N; i++ {
		strftime.Format(benchfmt, t)
	}
}

func BenchmarkAppendFormat(b *testing.B) {
	var d []byte
	var t time.Time
	for i := 0; i < b.N; i++ {
		d = strftime.AppendFormat(d[:0], benchfmt, t)
	}
}

func BenchmarkAppendFractionalSeconds(b *testing.B) {
	t := time.Unix(1234567890, 123456789)
	for _, format := range []string{"%L", "%f", "%N", "%FT%T.%NZ"} {
		b.Run(format, func(b *testing.B) {
			d := make([]byte, 0, 32)
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				d = strftime.AppendFormat(d[:0], format, t)
			}
		})
	}
}
