package objfilter

import (
	"reflect"
	"strings"
	"time"
)

type valueType int

const (
	unknownValue valueType = iota
	stringValue
	intValue
	timeValue
)

var comparators = []*valueComparator{
	{
		T1: stringValue,
		T2: stringValue,
		Cmp: func(v1, v2 Value) (int, bool) {
			return strings.Compare(v1.V.(string), v2.V.(string)), true
		},
	},
	{
		T1: intValue,
		T2: intValue,
		Cmp: func(v1, v2 Value) (int, bool) {
			return intCompare(v1.int64(), v2.int64()), true
		},
	},
	{
		T1: timeValue,
		T2: timeValue,
		Cmp: func(v1, v2 Value) (int, bool) {
			t1 := v1.time()
			t2 := v2.time()
			return t1.Compare(t2), true
		},
	},
	{
		T1: timeValue,
		T2: intValue,
		Cmp: func(v1, v2 Value) (int, bool) {
			t1 := v1.time()
			t2 := time.UnixMicro(v2.int64())
			return t1.Compare(t2), true
		},
	},
	{
		T1: timeValue,
		T2: stringValue,
		Cmp: func(v1, v2 Value) (int, bool) {
			t1 := v1.time()
			t2, err := parseTime(v2.V.(string))
			if err != nil {
				return 0, false
			}
			return t1.Compare(t2), true
		},
	},
}

type valueComparator struct {
	T1, T2 valueType
	Cmp    func(v1, v2 Value) (cmp int, ok bool)
}

func compareValues(v1, v2 Value) (cmp int, ok bool) {
	// invalid values cannot be compared
	if !v1.Ok || !v2.Ok {
		return 0, false
	}

	// compare
	for _, c := range comparators {
		if c.T1 == v1.typ() && c.T2 == v2.typ() {
			return c.Cmp(v1, v2)
		}

		// reverse match
		if c.T1 == v2.typ() && c.T2 == v1.typ() {
			cmp, ok = c.Cmp(v2, v1)
			return -cmp, ok
		}
	}

	return 0, false
}

func intCompare(v1, v2 int64) int {
	if v1 == v2 {
		return 0
	} else if v1 < v2 {
		return -1
	} else /* v1 > v2 */ {
		return 1
	}
}

func (v *Value) typ() valueType {
	if !v.Ok {
		return unknownValue
	}

	if reflect.ValueOf(v).IsNil() {
		return unknownValue
	}

	switch v.V.(type) {
	case string:
		return stringValue
	case int, int8, int16, int32, int64:
		return intValue
	case time.Time, *time.Time:
		return timeValue
	default:
		return unknownValue
	}
}

func (v *Value) int64() int64 {
	switch vv := v.V.(type) {
	case int:
		return int64(vv)
	case int8:
		return int64(vv)
	case int16:
		return int64(vv)
	case int32:
		return int64(vv)
	case int64:
		return int64(vv)
	default:
		return 0
	}
}

func (v *Value) time() time.Time {
	switch vv := v.V.(type) {
	case time.Time:
		return vv
	case *time.Time:
		return *vv
	default:
		return time.Time{}
	}
}

var timeFormats = []string{
	time.RFC3339,
	time.RFC3339Nano,
}

func parseTime(value string) (t time.Time, err error) {
	for _, layout := range timeFormats {
		t, err = time.Parse(layout, value)
		if err == nil {
			return
		}
	}
	return
}
