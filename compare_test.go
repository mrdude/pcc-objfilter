package objfilter

import (
	"fmt"
	"testing"
)

func TestCompare(t *testing.T) {
	type TestCase struct {
		V1, V2   any
		Expected int
		Ok       bool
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
	}

	for _, tc := range cases {
		name := fmt.Sprintf("compare(%v,%v)", stringifyValue(tc.V1), stringifyValue(tc.V2))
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
	default:
		return "unknown"
	}
}
