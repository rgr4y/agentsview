package server

import "go.kenn.io/agentsview/internal/promptset"

func (s *Server) promptDataDir() string {
	if s.cfg.DataDir != "" {
		return s.cfg.DataDir
	}
	return s.dataDir
}

func (s *Server) promptStore() *promptset.Store {
	return promptset.Open(s.promptDataDir())
}

func (s *Server) promptSet() promptset.Set {
	return s.promptStore().Load()
}
