package store

import (
	"sync"

	"logistics/internal/model"
)

// MemoryStore 内存数据存储实现。
type MemoryStore struct {
	mu            sync.RWMutex
	station       map[string]*model.Station
	parcel        map[string]*model.Package
	waybill       map[string]*model.Waybill
	trackingevent map[string]*model.TrackingEvent
}

// NewMemoryStore 创建空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		station:       make(map[string]*model.Station),
		parcel:        make(map[string]*model.Package),
		waybill:       make(map[string]*model.Waybill),
		trackingevent: make(map[string]*model.TrackingEvent),
	}
}

var _ Store = (*MemoryStore)(nil)
