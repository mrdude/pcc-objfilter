package objfilter

import (
	"fmt"
	"testing"
	"time"
)

func TestCompare(t *testing.T) {
	type TestCase struct {
		V1, V2   any
		Expected int
		Ok       bool
	}

	ts, err := time.Parse(time.RFC3339Nano, "2026-12-06T00:05:00.000000Z")
	if err != nil {
		t.Fatal(err)
	}

	cases := []*TestCase{
		{
			V1:       "0",
			V2:       "1",
			Expected: -1,
			Ok:       true,
		},
		{
			V1:       0,
			V2:       1,
			Expected: -1,
			Ok:       true,
		},
		{
			V1:       0,
			V2:       "1",
			Expected: 0,
			Ok:       false,
		},
		{
			V1:       time.Now().UTC(),
			V2:       time.Now().UTC().Add(5 * time.Minute),
			Expected: -1,
			Ok:       true,
		},
		{
			V1:       0,
			V2:       time.Now().UTC(),
			Expected: -1,
			Ok:       true,
		},
		{
			V1:       "2026-12-06T00:00:00.000000Z",
			V2:       ts,
			Expected: -1,
			Ok:       true,
		},
	}

	for idx, tc := range cases {
		name := fmt.Sprintf("%d.compare(%v,%v)", idx, stringifyValue(tc.V1), stringifyValue(tc.V2))
		t.Run(name, func(t *testing.T) {
			var (
				v1 = Value{V: tc.V1, Ok: true}
				v2 = Value{V: tc.V2, Ok: true}
			)
			cmp, ok := compareValues(v1, v2)

			if tc.Ok != ok {
				t.Fatal("failed to compare values")
			}

			if tc.Ok && cmp != tc.Expected {
				t.Fatalf("got %d, expected %d", cmp, tc.Expected)
			}
		})
	}
}

func stringifyValue(v any) string {
	switch vv := v.(type) {
	case string:
		return fmt.Sprintf(`\"%s\"`, vv)
	case int:
		return fmt.Sprintf("%d", vv)
	case time.Time:
		return vv.Format(time.RFC3339Nano)
	default:
		return "unknown"
	}
}
