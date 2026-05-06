package tenant

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PoolManager struct {
	mu    sync.Mutex
	pools map[string]*pgxpool.Pool
}

func NewPoolManager() *PoolManager {
	return &PoolManager{
		pools: map[string]*pgxpool.Pool{},
	}
}

func (m *PoolManager) GetPool(databaseURL string) (*pgxpool.Pool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if pool, ok := m.pools[databaseURL]; ok {
		return pool, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	m.pools[databaseURL] = pool
	return pool, nil
}

func (m *PoolManager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for key, pool := range m.pools {
		pool.Close()
		delete(m.pools, key)
	}
}
