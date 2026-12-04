package day1

import (
	"io"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadFile(fileName string) ([]int, error) {
	f, err := os.OpenFile(fileName, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	content, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	readLines := strings.Split(string(content), "\r\n")

	input := make([]int, 0)
	for _, l := range readLines {
		v, err := strconv.Atoi(l)
		if err != nil {
			return nil, err
		}
		input = append(input, v)
	}
	return input, nil
}

func maxOccurence(counts map[int]int) int {
	max := 0
	value := 0
	for v, c := range counts {
		if c >= max {
			value = v
			max = c
			continue
		}
	}
	delete(counts, value)
	return value
}

func minOccurence(counts map[int]int) int {
	min := 0
	value := 0
	for v, c := range counts {
		if c <= min || min == 0 {
			value = v
			min = c
			continue
		}
	}
	delete(counts, value)
	return value
}

func findTop3(input []int) (int, int) {
	counts := make(map[int]int)
	for _, s := range input {
		counts[s]++
	}
	return maxOccurence(counts) * maxOccurence(counts) * maxOccurence(counts),
		minOccurence(counts) * minOccurence(counts) * minOccurence(counts)
}
func TestFindTopThree(t *testing.T) {
	values, err := loadFile("inputTest.txt")
	require.NoError(t, err)
	vMax, vMin := findTop3(values)
	assert.NoError(t, err)
	assert.Equal(t, vMax, 186276)
	assert.Equal(t, vMin, 193050)

	values, err = loadFile("input.txt")
	require.NoError(t, err)
	vMax, vMin = findTop3(values)
	assert.NoError(t, err)
	assert.Equal(t, vMax, 273992372)
	assert.Equal(t, vMin, 100606968)
}
