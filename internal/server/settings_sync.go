package server

// 设置确认仅发给主动声明能力的新手机，原客户端帧序列保持不变。
const settingsCapability = "engine-config-v1"

type EngineConfigFrame struct {
	V      int            `json:"v"`
	T      string         `json:"t"`
	Engine EngineSettings `json:"engine"`
	Limits ResourceHints  `json:"limits"`
}
type EngineSettings struct {
	Depth      int `json:"depth"`
	HashMB     int `json:"hash_mb"`
	Threads    int `json:"threads"`
	MultiPV    int `json:"multi_pv"`
	MoveTimeMS int `json:"movetime_ms"`
}
type ResourceHints struct {
	MaxHashMB  int `json:"max_hash_mb"`
	MaxThreads int `json:"max_threads"`
}

func init() { frameFactories["engine_config"] = func() any { return &EngineConfigFrame{} } }

func (s *Server) SetResourceHints(hash, threads int) {
	s.resourceHints = ResourceHints{MaxHashMB: hash, MaxThreads: threads}
}

func (s *Server) sendEngineConfig(c *Conn) {
	if !c.configUpdates.Load() {
		return
	}
	t, ok := s.eng.(EngineTuner)
	if !ok {
		return
	}
	_ = c.Send(EngineConfigFrame{V: 1, T: "engine_config", Engine: EngineSettings{Depth: t.Depth(), HashMB: t.HashMB(), Threads: t.Threads(), MultiPV: t.MultiPV(), MoveTimeMS: t.MoveTimeMS()}, Limits: s.resourceHints})
}

func (s *Server) broadcastEngineConfig() {
	s.hub.mu.Lock()
	var peers []*Conn
	for c := range s.hub.conns {
		if c.authed.Load() && c.configUpdates.Load() {
			peers = append(peers, c)
		}
	}
	s.hub.mu.Unlock()
	for _, c := range peers {
		s.sendEngineConfig(c)
	}
}
