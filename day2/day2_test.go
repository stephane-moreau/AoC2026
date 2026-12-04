package day2

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	waypoints = "roygbv"
	input     = "brrgoooogrovgvrovoobovrrorogbbvbovrvvoobgvobrvorgbvorgbvooorrbbvbboorvrbrbbgoogorvogrgvvobvbovogvrogooobbgoggroorrobrvobvbborbboovobvgvgvobovrrovvgggrorobvrggorgoggrrovobgrborrorggrgvoborrbggvorgvgooobooogbrrgvvvgbovvbgrgobrvvogbrvvoggvgogbogbogvbrvorbvorvoobobvgobvgbvrgorbobrogggrgogovrobbrgrgrgogbgogvovbvboorgbvgbvvbogvrgggvorvoggvbrrrrgbvbgbboobborbovgogvoobgbgrborgooogvvrrbvovobbvgvgvbovovgbrvbggvrogrovvbgbvbgobobbrbrorrbobvbbgorogggoggggovrbbobvvrvvbbrogobgvrvrbrvgvvggoorrbbogbvrrrbbogrggoborgrobvoobbgvbgbgogvvbvbvbvrrvorbrbbbggvgbggggbvobobogrvvbrgrobvvgoggbbvrgbbrogrooobvoogoovbvovbvobovbgoobvogvovborvrvrorgooorbogggoooggogbrvvgovrbbvborovbbvrrbvvgoggrgvoggbrbobgoggorgbgvgggooovooroorobgooggbobogvoooggogorggorgovgovgoboooggbgoggbgogobrggrovgbrovrgvovvvorogoobgovbrvvogbvbrgborooogrbbovgrbborvorgvgbbooogrvgborvbgvvvrrboorggoggrorogbvroggobovvgbgvvbgrvrobovvrggbovvvrobboogovvgbgogvgbbgobbbbgbg"
)

func length(pgm string) int {
	pos := 0
	res := 0
	for i := range pgm {
		newPos := 1
		for waypoints[(pos+newPos)%len(waypoints)] != pgm[i] {
			newPos++
		}
		res += newPos
		pos = pos + newPos
	}
	return res
}

func maxLength(pgm string) int {
	numLetters := make(map[byte]int)
	for i := range pgm {
		numLetters[pgm[i]]++
	}
	distance := make(map[byte][]byte)
	for i := range waypoints {
		distance[waypoints[i]] = append([]byte(waypoints[i+1:]), []byte(waypoints)...)
	}

	res := 0
	curPos := byte('r')
	for len(numLetters) != 0 {
		maxDistance := 0
		var letter byte
		var count int
		for c, v := range numLetters {
			if bytes.IndexByte(distance[curPos], c)+1 > maxDistance {
				maxDistance = bytes.IndexByte(distance[curPos], c) + 1
				letter = c
				count = v
			}
		}
		if letter == curPos {
			res += maxDistance * count
		} else {
			res += maxDistance + 6*(count-1)
			curPos = letter
		}
		delete(numLetters, letter)
	}
	return res
}

func TestProgramLength(t *testing.T) {
	assert.Equal(t, length("obbvb"), 16)
	assert.Equal(t, length("roygbv"), 11)
	assert.Equal(t, length("vbgyor"), 30)
	assert.Equal(t, length("vvvvvv"), 35)
	assert.Equal(t, length(input), 3225)
}

func TestProgramMaxLength(t *testing.T) {
	assert.Equal(t, maxLength("vrvbvg"), 33)
	assert.Equal(t, maxLength("groovyyoyo"), 55)
	assert.Equal(t, maxLength("roygbvroygbvroygbv"), 103)
	assert.Equal(t, maxLength(input), 5455)
}
