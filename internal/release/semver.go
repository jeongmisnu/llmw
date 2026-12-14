package release

// 릴리스 판의 새 버전 확인 (위키 SPEC-llmw-stable "새 버전 확인"): GitHub 릴리스 태그와 SemVer로 견준다.

import (
	"strconv"
	"strings"
)

// Version은 SemVer 판 하나.
type Version struct {
	nums [3]int
	pre  []string // "beta.2" → ["beta", "2"]. 비면 정식
}

// Parse는 "v1.2.3", "1.2.3-beta.1"을 읽는다. 빌드 꼬리(+...)는 버린다.
// git describe 꼬리(1.2.3-beta.1-4-gabc1234)나 "-dirty"가 붙은 개발 빌드는 릴리스가 아니라 false.
func Parse(s string) (Version, bool) {
	s = strings.TrimPrefix(s, "v")
	s, _, _ = strings.Cut(s, "+")
	core, pre, hasPre := strings.Cut(s, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, false
	}
	var v Version
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return Version{}, false
		}
		v.nums[i] = n
	}
	if hasPre {
		if pre == "" || strings.Contains(pre, "-") || strings.Contains(pre, "dirty") {
			return Version{}, false
		}
		v.pre = strings.Split(pre, ".")
	}
	return v, true
}

// FromBuild는 llmw 버전이 릴리스 판(태그로 빌드)인지. ldflags 없는 빌드의 기본값 0.0.1-dev와
// 빌드 꼬리(+...)가 붙은 미리보기 빌드는 아니다.
func FromBuild(version string) (Version, bool) {
	if strings.HasPrefix(version, "0.0.1-") || strings.Contains(version, "+") { // 기본값·미리보기 빌드(0.0.1-test+pr14)
		return Version{}, false
	}
	return Parse(version)
}

// Prerelease는 베타·rc 같은 프리릴리스인지.
func (v Version) Prerelease() bool { return len(v.pre) > 0 }

// Less는 SemVer 2.0 순서: 숫자 셋, 그다음 프리릴리스(없는 쪽이 더 높다).
func (v Version) Less(o Version) bool {
	for i := range v.nums {
		if v.nums[i] != o.nums[i] {
			return v.nums[i] < o.nums[i]
		}
	}
	if len(v.pre) == 0 || len(o.pre) == 0 {
		return len(v.pre) > 0 && len(o.pre) == 0
	}
	for i := 0; i < len(v.pre) && i < len(o.pre); i++ {
		a, b := v.pre[i], o.pre[i]
		if a == b {
			continue
		}
		an, aerr := strconv.Atoi(a)
		bn, berr := strconv.Atoi(b)
		switch {
		case aerr == nil && berr == nil:
			return an < bn
		case aerr == nil:
			return true // 숫자는 글자보다 낮다
		case berr == nil:
			return false
		default:
			return a < b
		}
	}
	return len(v.pre) < len(o.pre)
}

// String은 "v1.2.3-beta.1" 모양 (빌드 꼬리 없이).
func (v Version) String() string {
	s := "v" + strconv.Itoa(v.nums[0]) + "." + strconv.Itoa(v.nums[1]) + "." + strconv.Itoa(v.nums[2])
	if len(v.pre) > 0 {
		s += "-" + strings.Join(v.pre, ".")
	}
	return s
}
