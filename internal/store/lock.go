package store

// 위키 쓰기 잠금 (SPEC-llmw-concurrency). 여러 AI가 동시에 llmw로 쓰면 번호가 겹치거나
// 고친 내용·변경 이력이 소리 없이 사라진다. 쓰는 명령은 위키 하나의 잠금(<위키>/.llmw/lock)을
// 잡고 한 번에 하나씩 돈다. 잠금은 OS 파일 잠금이라 프로세스가 죽으면 OS가 풀어 준다.
// 읽는 명령은 잠그지 않는다: 파일은 WriteFile로 통째로 바뀌므로 반쪽 파일을 보지 않는다.

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

// LockFile은 잠금 파일 이름 (<위키>/.llmw/lock). 저장 기록 대상이 아니다 (.llmw 안).
const LockFile = "lock"

// LockWait은 다른 llmw의 쓰기가 끝나길 기다리는 최대 시간. LockNotice가 지나면 한 번 알린다.
var (
	LockWait   = 10 * time.Second
	LockNotice = 3 * time.Second
	lockPoll   = 25 * time.Millisecond
)

// ErrBusy는 LockWait 동안 잠금을 못 잡았을 때.
var ErrBusy = errors.New("another llmw is writing to this wiki")

// Lock은 잡은 위키 쓰기 잠금.
type Lock struct{ f *os.File }

// LockWiki는 root 위키의 쓰기 잠금을 잡는다. 기다림이 LockNotice를 넘으면 waiting을 한 번 부른다.
func LockWiki(root string, waiting func()) (*Lock, error) {
	dir := filepath.Join(root, Dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, LockFile), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	told := false
	for {
		ok, err := tryLock(f)
		if err != nil {
			f.Close()
			return nil, err
		}
		if ok {
			return &Lock{f: f}, nil
		}
		waited := time.Since(start)
		if waited >= LockWait {
			f.Close()
			return nil, ErrBusy
		}
		if !told && waited >= LockNotice && waiting != nil {
			waiting()
			told = true
		}
		time.Sleep(lockPoll)
	}
}

// Unlock은 잠금을 푼다. nil이어도 된다.
func (l *Lock) Unlock() {
	if l == nil || l.f == nil {
		return
	}
	unlock(l.f)
	l.f.Close()
	l.f = nil
}
