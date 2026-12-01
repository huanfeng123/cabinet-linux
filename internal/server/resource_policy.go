package server

// SetTunePolicy 在服务启动前注册资源预算；Windows 入口不设置时保留原行为。
func (s *Server) SetTunePolicy(policy func(string, int) (int, string)) {
	s.tunePolicy = policy
}

func (s *Server) normalizeTune(kind string, v int) (int, string) {
	if s.tunePolicy == nil {
		return v, ""
	}
	return s.tunePolicy(kind, v)
}
