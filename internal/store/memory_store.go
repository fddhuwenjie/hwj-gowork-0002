package store

import (
	"errors"
	"sync"

	"coresample/internal/domain"
)

// MemoryStore 是线程安全的内存存储实现。
type MemoryStore struct {
	mu           sync.RWMutex
	boxes        map[string]domain.CoreBox
	applications map[string]domain.SampleApplication
	records      map[string]domain.IssuedRecord
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		boxes:        make(map[string]domain.CoreBox),
		applications: make(map[string]domain.SampleApplication),
		records:      make(map[string]domain.IssuedRecord),
	}
}

// CreateBox 保存岩芯箱。
func (s *MemoryStore) CreateBox(box domain.CoreBox) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.boxes[box.ID]; exists {
		return errors.New("box already exists")
	}
	s.boxes[box.ID] = box
	return nil
}

// GetBox 根据 ID 获取岩芯箱。
func (s *MemoryStore) GetBox(id string) (domain.CoreBox, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	box, ok := s.boxes[id]
	return box, ok
}

// CreateApplication 保存取样申请。
func (s *MemoryStore) CreateApplication(app domain.SampleApplication) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.applications[app.ID]; exists {
		return errors.New("application already exists")
	}
	s.applications[app.ID] = app
	return nil
}

// GetApplication 根据 ID 获取申请。
func (s *MemoryStore) GetApplication(id string) (domain.SampleApplication, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	app, ok := s.applications[id]
	return app, ok
}

// UpdateApplication 更新申请状态。
func (s *MemoryStore) UpdateApplication(app domain.SampleApplication) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.applications[app.ID]; !exists {
		return errors.New("application not found")
	}
	s.applications[app.ID] = app
	return nil
}

// CreateIssuedRecord 保存发放记录。
func (s *MemoryStore) CreateIssuedRecord(record domain.IssuedRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.records[record.ID]; exists {
		return errors.New("record already exists")
	}
	s.records[record.ID] = record
	return nil
}

// GetIssuedRecord 获取发放记录。
func (s *MemoryStore) GetIssuedRecord(id string) (domain.IssuedRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.records[id]
	return record, ok
}

// UpdateIssuedRecord 更新发放记录（如归还量）。
func (s *MemoryStore) UpdateIssuedRecord(record domain.IssuedRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.records[record.ID]; !exists {
		return errors.New("record not found")
	}
	s.records[record.ID] = record
	return nil
}

// GetAllApplications 返回所有申请（用于区间重叠检查）。
func (s *MemoryStore) GetAllApplications() []domain.SampleApplication {
	s.mu.RLock()
	defer s.mu.RUnlock()
	apps := make([]domain.SampleApplication, 0, len(s.applications))
	for _, app := range s.applications {
		apps = append(apps, app)
	}
	return apps
}

// GetRecordsByBoxID 返回某岩芯箱的所有发放记录。
func (s *MemoryStore) GetRecordsByBoxID(boxID string) []domain.IssuedRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []domain.IssuedRecord
	for _, record := range s.records {
		if record.BoxID == boxID {
			result = append(result, record)
		}
	}
	return result
}
