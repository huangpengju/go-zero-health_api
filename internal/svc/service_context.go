// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package svc

import (
	"health_api/internal/checker"
	"health_api/internal/config"
	"sync"
)

type ServiceContext struct {
	mu        sync.RWMutex
	config    config.Config
	dbChecker *checker.DBChecker
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		config:    c,
		dbChecker: checker.NewDBChecker(c.DB.DataSource),
	}
}

func (s *ServiceContext) Config() config.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.config
}

func (s *ServiceContext) DBChecker() *checker.DBChecker {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.dbChecker
}

func (s *ServiceContext) Reload(c config.Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config = c
	s.dbChecker = checker.NewDBChecker(c.DB.DataSource)
}
