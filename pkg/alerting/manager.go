package alerting

import (
	"context"
	"sync"
	"time"

	"github.com/puzhihao/promhub/pkg/db"
	"github.com/puzhihao/promhub/pkg/logging"
)

type Manager struct {
	factory   db.ShareDaoFactory
	evaluator *Evaluator

	mu      sync.Mutex
	running map[uint64]bool
	nextRun map[uint64]time.Time
}

func NewManager(factory db.ShareDaoFactory) *Manager {
	return &Manager{
		factory:   factory,
		evaluator: NewEvaluator(factory),
		running:   map[uint64]bool{},
		nextRun:   map[uint64]time.Time{},
	}
}

func (m *Manager) Start(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.tick(ctx)
			}
		}
	}()
}

func (m *Manager) tick(ctx context.Context) {
	virtualDatasources, err := m.factory.VirtualDatasource().ListRuleEnabled(ctx)
	if err != nil {
		logging.Errorf("list rule-enabled virtual datasources failed err=%v", err)
		return
	}

	now := time.Now()
	for _, item := range virtualDatasources {
		interval := time.Duration(item.RuleEvalIntervalSeconds) * time.Second
		if interval <= 0 {
			interval = 30 * time.Second
		}

		m.mu.Lock()
		if m.running[item.ID] || now.Before(m.nextRun[item.ID]) {
			m.mu.Unlock()
			continue
		}
		m.running[item.ID] = true
		m.nextRun[item.ID] = now.Add(interval)
		m.mu.Unlock()

		go func(virtualDatasourceID uint64) {
			defer func() {
				m.mu.Lock()
				m.running[virtualDatasourceID] = false
				m.mu.Unlock()
			}()
			evalCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			if err := m.evaluator.EvaluateVirtualDatasource(evalCtx, virtualDatasourceID); err != nil {
				logging.Errorf("evaluate virtual datasource rules failed virtual_datasource_id=%d err=%v", virtualDatasourceID, err)
			}
		}(item.ID)
	}
}
