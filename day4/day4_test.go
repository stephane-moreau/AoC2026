package day4

import (
	"io"
	"iter"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadFile(fileName string) ([]string, error) {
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
	return readLines, nil
}

func match(pattern, barcode string) bool {
	for i := range pattern {
		if pattern[i] != barcode[i] && barcode[i] != '?' && pattern[i] != '?' {
			return false
		}
	}
	return true
}
func isMinimalPattern(pattern, barcode string) bool {
	iMax := len(barcode) / len(pattern)
	s := len(pattern)
	for i := 0; i <= iMax; i++ {
		if i == iMax {
			if !match(pattern[:len(barcode)-i*s], barcode[i*s:]) {
				return false
			}
			break
		}
		if !match(pattern, barcode[i*s:(i+1)*s]) {
			return false
		}
	}
	return true
}

func patchPattern(basePattern []byte, ndx int, yield func(string) bool) bool {
	if ndx == len(basePattern) {
		return yield(string(basePattern))
	}
	if basePattern[ndx] != '?' {
		return patchPattern(basePattern, ndx+1, yield)
	}
	for _, c := range "roygbv" {
		basePattern[ndx] = byte(c)
		if !patchPattern(basePattern, ndx+1, yield) {
			return false
		}
	}
	basePattern[ndx] = '?'
	return true
}

func genTestPattern(pattern string) iter.Seq[string] {
	if !strings.Contains(pattern, "?") {
		return func(yield func(string) bool) {
			yield(pattern)
		}
	}
	return func(yield func(string) bool) {
		basePattern := []byte(pattern)
		patchPattern(basePattern, 0, yield)
	}
}

func reducePattern(pattern, barcode string) string {
	iMax := len(barcode) / len(pattern)
	s := len(pattern)
	newPattern := []byte(pattern)
	for i := 0; i <= iMax; i++ {
		if i == iMax {
			for j := 0; j < len(barcode)-i*s; j++ {
				if pattern[j] == '?' && barcode[i*s+j] != '?' {
					newPattern[j] = barcode[i*s+j]
				}
			}
			break
		}
		for j := 0; j < len(pattern); j++ {
			if pattern[j] == '?' && barcode[i*s+j] != '?' {
				newPattern[j] = barcode[i*s+j]
			}
		}
	}
	return string(newPattern)
}

func shortestBarcodeLen(l string) int {
	shorten := strings.Trim(l, "?")
	for s := 1; s < len(shorten); s++ {
		pattern := shorten[:s]
		// Even with variable parts, pattern must match barcode on non "variable" ones
		if !isMinimalPattern(pattern, shorten) {
			continue
		}
		// If pattern can be used with variable parts remove variable parts that are expected constant on barcode
		// for inputTest2.txt
		// initial pattern is      : rro???g?g?????r? (6^10 = 60M+ tests)
		// reduced pattern becomes : rrovbrgog?yy?vro (6^2 = 36 tests)
		// for real input: 6^1082 tests replaced with 6^10...
		pattern = reducePattern(pattern, shorten)
		for testPattern := range genTestPattern(pattern) {
			if isMinimalPattern(testPattern, shorten) {
				return s
			}
		}
	}
	if len(shorten) == 0 {
		return 1
	}
	return len(shorten)
}

func shortestInstructions(lines []string) int {
	res := 0
	for _, l := range lines {
		res += shortestBarcodeLen(l)
	}
	return res
}

func TestBarcodeGen(t *testing.T) {
	lines, err := loadFile("inputTest.txt")
	require.NoError(t, err)
	assert.Equal(t, 16, shortestInstructions(lines))

	lines, err = loadFile("input.txt")
	require.NoError(t, err)
	assert.Equal(t, 8119, shortestInstructions(lines))
}

func TestSingleBarcodeGen(t *testing.T) {
	lines, err := loadFile("inputTest2.txt")
	require.NoError(t, err)
	assert.Equal(t, 16, shortestBarcodeLen(strings.Join(lines, "")))

	lines, err = loadFile("input.txt")
	require.NoError(t, err)
	assert.Equal(t, 1610, shortestBarcodeLen(strings.Join(lines, "")))
}
