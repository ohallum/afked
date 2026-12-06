package layout

import (
	"strconv"
	"strings"
)

// PathSeg is one absolute path command: M, L, C or Z. H/V/Q from the
// generated outlines are normalised to L and C.
type PathSeg struct {
	Cmd byte
	Pts [][2]float64
}

// ParsePath parses the absolute SVG path subset that fontTools emits
// (M L H V C Q Z). Unknown input yields what was parsed so far.
func ParsePath(d string) []PathSeg {
	var segs []PathSeg
	var cur, start [2]float64
	i := 0
	nums := func(n int) ([]float64, bool) {
		out := make([]float64, 0, n)
		for len(out) < n {
			for i < len(d) && (d[i] == ' ' || d[i] == ',') {
				i++
			}
			j := i
			for j < len(d) && (d[j] == '-' && j == i || d[j] == '.' || d[j] >= '0' && d[j] <= '9' || d[j] == 'e') {
				j++
			}
			if j == i {
				return out, false
			}
			f, err := strconv.ParseFloat(d[i:j], 64)
			if err != nil {
				return out, false
			}
			out = append(out, f)
			i = j
		}
		return out, true
	}
	for i < len(d) {
		c := d[i]
		if c == ' ' {
			i++
			continue
		}
		i++
		switch c {
		case 'M', 'L':
			for {
				p, ok := nums(2)
				if !ok {
					break
				}
				cur = [2]float64{p[0], p[1]}
				if c == 'M' {
					start = cur
					segs = append(segs, PathSeg{'M', [][2]float64{cur}})
					c = 'L'
				} else {
					segs = append(segs, PathSeg{'L', [][2]float64{cur}})
				}
				if !moreNums(d, i) {
					break
				}
			}
		case 'H', 'V':
			for {
				p, ok := nums(1)
				if !ok {
					break
				}
				if c == 'H' {
					cur[0] = p[0]
				} else {
					cur[1] = p[0]
				}
				segs = append(segs, PathSeg{'L', [][2]float64{cur}})
				if !moreNums(d, i) {
					break
				}
			}
		case 'C':
			for {
				p, ok := nums(6)
				if !ok {
					break
				}
				segs = append(segs, PathSeg{'C', [][2]float64{{p[0], p[1]}, {p[2], p[3]}, {p[4], p[5]}}})
				cur = [2]float64{p[4], p[5]}
				if !moreNums(d, i) {
					break
				}
			}
		case 'Q':
			for {
				p, ok := nums(4)
				if !ok {
					break
				}
				q := [2]float64{p[0], p[1]}
				e := [2]float64{p[2], p[3]}
				c1 := [2]float64{cur[0] + 2.0/3*(q[0]-cur[0]), cur[1] + 2.0/3*(q[1]-cur[1])}
				c2 := [2]float64{e[0] + 2.0/3*(q[0]-e[0]), e[1] + 2.0/3*(q[1]-e[1])}
				segs = append(segs, PathSeg{'C', [][2]float64{c1, c2, e}})
				cur = e
				if !moreNums(d, i) {
					break
				}
			}
		case 'Z', 'z':
			segs = append(segs, PathSeg{Cmd: 'Z'})
			cur = start
		default:
			return segs
		}
	}
	return segs
}

func moreNums(d string, i int) bool {
	s := strings.TrimLeft(d[i:], " ,")
	return s != "" && (s[0] == '-' || s[0] == '.' || s[0] >= '0' && s[0] <= '9')
}
