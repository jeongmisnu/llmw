package store

import (
	"fmt"
	"strings"
)

// LineDiff는 두 글의 줄 단위 차이를 `-`/`+` 줄과 앞뒤 context 줄로 돌려준다 (같으면 "").
func LineDiff(a, b string, context int) string {
	x, y := splitLines(a), splitLines(b)
	// 앞뒤 같은 줄은 빼고 가운데만 LCS로 비교한다.
	pre := 0
	for pre < len(x) && pre < len(y) && x[pre] == y[pre] {
		pre++
	}
	suf := 0
	for suf < len(x)-pre && suf < len(y)-pre && x[len(x)-1-suf] == y[len(y)-1-suf] {
		suf++
	}
	mx, my := x[pre:len(x)-suf], y[pre:len(y)-suf]
	if len(mx) == 0 && len(my) == 0 {
		return ""
	}
	type op struct {
		k    byte // ' ', '-', '+'
		line string
		ln   int // 옛 글의 줄 번호 (1부터)
	}
	var ops []op
	for i := 0; i < pre; i++ {
		ops = append(ops, op{' ', x[i], i + 1})
	}
	n, m := len(mx), len(my)
	if n*m > 4_000_000 { // 너무 크면 통째로 바뀐 것으로 본다
		for i, l := range mx {
			ops = append(ops, op{'-', l, pre + i + 1})
		}
		for _, l := range my {
			ops = append(ops, op{'+', l, 0})
		}
	} else {
		lcs := make([][]int32, n+1)
		for i := range lcs {
			lcs[i] = make([]int32, m+1)
		}
		for i := n - 1; i >= 0; i-- {
			for j := m - 1; j >= 0; j-- {
				if mx[i] == my[j] {
					lcs[i][j] = lcs[i+1][j+1] + 1
				} else if lcs[i+1][j] >= lcs[i][j+1] {
					lcs[i][j] = lcs[i+1][j]
				} else {
					lcs[i][j] = lcs[i][j+1]
				}
			}
		}
		i, j := 0, 0
		for i < n || j < m {
			switch {
			case i < n && j < m && mx[i] == my[j]:
				ops = append(ops, op{' ', mx[i], pre + i + 1})
				i++
				j++
			case j < m && (i == n || lcs[i][j+1] > lcs[i+1][j]):
				ops = append(ops, op{'+', my[j], 0})
				j++
			default:
				ops = append(ops, op{'-', mx[i], pre + i + 1})
				i++
			}
		}
	}
	for i := len(x) - suf; i < len(x); i++ {
		ops = append(ops, op{' ', x[i], i + 1})
	}
	// 바뀐 줄 근처만 보여 준다.
	show := make([]bool, len(ops))
	for i, o := range ops {
		if o.k != ' ' {
			for k := i - context; k <= i+context; k++ {
				if k >= 0 && k < len(ops) {
					show[k] = true
				}
			}
		}
	}
	var out strings.Builder
	gap := false
	for i, o := range ops {
		if !show[i] {
			gap = true
			continue
		}
		if gap || i == 0 {
			ln := o.ln
			if ln == 0 {
				for k := i; k >= 0; k-- {
					if ops[k].ln > 0 {
						ln = ops[k].ln
						break
					}
				}
			}
			if ln == 0 {
				ln = 1
			}
			fmt.Fprintf(&out, "@@ %d\n", ln)
			gap = false
		}
		out.WriteByte(o.k)
		out.WriteString(o.line)
		out.WriteByte('\n')
	}
	return out.String()
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}
