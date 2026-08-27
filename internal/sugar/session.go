package sugar

import "sync"

type LiveSession struct {
	mu    sync.Mutex
	label string
	n     int
}

func NewLiveSession(label string) *LiveSession {
	return &LiveSession{label: label}
}

func (s *LiveSession) Inc() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
}

func (s *LiveSession) Value() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

func CloneSession(s *LiveSession) *LiveSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 同步走动计数：克隆必须携带源会话当前的 n，否则从 0 起步会让
	// 后续 Inc() 与源会话早期编号重叠，造成分叉编号错乱。
	return &LiveSession{label: s.label, n: s.n}
}
