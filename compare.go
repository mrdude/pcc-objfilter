package objfilter

import (
	"reflect"
	"strings"
)

type valueType int

const (
	unknownValue valueType = iota
	stringValue
	intValue
)

var comparators = []*valueComparator{
	{
		T1: stringValue,
		T2: stringValue,
		Cmp: func(v1, v2 Value) int {
			return strings.Compare(v1.V.(string), v2.V.(string))
		},
	},
	{
		T1: intValue,
		T2: intValue,
		Cmp: func(v1, v2 Value) int {
			return intCompare(v1.int64(), v2.int64())
		},
	},
}

type valueComparator struct {
	T1, T2 valueType
	Cmp    func(v1, v2 Value) int
}

func compareValues(v1, v2 Value) (cmp int, ok bool) {
	// invalid values cannot be compared
	if !v1.Ok || !v2.Ok {
		return 0, false
	}

	// compare
	for _, c := range comparators {
		if c.T1 == v1.typ() && c.T2 == v2.typ() {
			return c.Cmp(v1, v2), true
		}

		// reverse match
		if c.T1 == v2.typ() && c.T2 == v1.typ() {
			return -c.Cmp(v2, v1), true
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
