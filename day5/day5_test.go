package day5

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type operation struct {
	id    string
	apply func(int) int
}

var opsTest = []operation{
	{
		"[9]",
		func(v int) int {
			return v*10 + 9
		},
	},
	{
		"[*9]",
		func(v int) int {
			return v * 9
		},
	},
	{
		"[/2]",
		func(v int) int {
			return v / 2
		},
	},
	{
		"[1->9]",
		func(v int) int {
			str := strconv.Itoa(v)
			str = strings.ReplaceAll(str, "1", "9")
			v, _ = strconv.Atoi(str)
			return v
		},
	},
	{
		"[oct]",
		func(v int) int {
			str := fmt.Sprintf("%o", v)
			v, _ = strconv.Atoi(str)
			return v
		},
	},
	{
		"[bksp]",
		func(v int) int {
			return v / 10
		},
	},
}

var ops = []operation{
	{
		"[0->3]",
		func(v int) int {
			str := strconv.Itoa(v)
			str = strings.ReplaceAll(str, "0", "3")
			v, _ = strconv.Atoi(str)
			return v
		},
	},
	{
		"[/2]",
		func(v int) int {
			return v / 2
		},
	},
	{
		"[9]",
		func(v int) int {
			return v*10 + 9
		},
	},
	{
		"[bksp]",
		func(v int) int {
			return v / 10
		},
	},
	{
		"[oct]",
		func(v int) int {
			str := fmt.Sprintf("%o", v)
			v, _ = strconv.Atoi(str)
			return v
		},
	},
	{
		"[*5]",
		func(v int) int {
			return v * 5
		},
	},
	{
		"[1->9]",
		func(v int) int {
			str := strconv.Itoa(v)
			str = strings.ReplaceAll(str, "1", "9")
			v, _ = strconv.Atoi(str)
			return v
		},
	},
	{
		"[4]",
		func(v int) int {
			return v*10 + 4
		},
	},
	{
		"[*7]",
		func(v int) int {
			return v * 7
		},
	},
}

func applyOps(oper []operation, vals []int) []int {
	for _, c := range vals {
		for _, op := range oper {
			n := op.apply(c)
			if !slices.Contains(vals, n) && n < 10000 {
				vals = append(vals, n)
			}
		}
	}
	return vals
}

func possibleValues(operations []operation, round int) []int {
	vals := []int{0}
	for range round {
		vals = applyOps(operations, vals)
	}
	return vals
}

func allValues(operations []operation) []int {
	vals := []int{0}
	l := 0
	for l != len(vals) {
		l = len(vals)
		vals = applyOps(operations, vals)
	}
	return vals
}

func sum(vals []int) int {
	s := 0
	for _, v := range vals {
		s += v
	}
	return s
}

func TestUpto3Buttons(t *testing.T) {
	assert.Equal(t, 4268, sum(possibleValues(opsTest, 3)))
	assert.Equal(t, 18997, sum(possibleValues(ops, 3)))
}

func TestAllButtons(t *testing.T) {
	assert.Equal(t, 35332647, sum(allValues(opsTest)))
	assert.Equal(t, 41593922, sum(allValues(ops)))
}
