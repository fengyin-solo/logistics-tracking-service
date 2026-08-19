// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"logistics/internal/model"
)

var (
	// ErrNotFound 记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateStation(e *model.Station) error
	GetStation(id string) (*model.Station, error)
	GetStationByName(v string) (*model.Station, error)
	ListStations() []*model.Station
	UpdateStation(e *model.Station) error
	DeleteStation(id string) error
	CreatePackage(e *model.Package) error
	GetPackage(id string) (*model.Package, error)
	GetPackageByCode(v string) (*model.Package, error)
	ListPackages() []*model.Package
	UpdatePackage(e *model.Package) error
	DeletePackage(id string) error
	CreateWaybill(e *model.Waybill) error
	GetWaybill(id string) (*model.Waybill, error)
	GetWaybillByNumber(v string) (*model.Waybill, error)
	ListWaybills() []*model.Waybill
	UpdateWaybill(e *model.Waybill) error
	DeleteWaybill(id string) error
	CreateTrackingEvent(e *model.TrackingEvent) error
	GetTrackingEvent(id string) (*model.TrackingEvent, error)
	ListTrackingEvents() []*model.TrackingEvent
	UpdateTrackingEvent(e *model.TrackingEvent) error
	DeleteTrackingEvent(id string) error
}
