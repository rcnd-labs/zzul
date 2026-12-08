// Package lock 은 DB 파일을 한 프로세스만 쓰게 하는 잠금 파일이다.
package lock

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// File 은 path 를 독점으로 잠근다. 이미 잠겨 있으면 오류이다. 프로세스가 끝나면 잠금은 풀린다.
// (같은 DB 와 복제본에 두 프로세스가 쓰는 것을 막는다)
func File(path string) (unlock func() error, err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("lock: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("lock: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("lock: another process is using %s", path)
		}
		return nil, fmt.Errorf("lock: %w", err)
	}
	return f.Close, nil // 파일은 지우지 않는다. 지우면 다른 프로세스가 다른 파일을 잠글 수 있다
}
