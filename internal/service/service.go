package service

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"coresample/internal/domain"
)

// Store 定义存储接口，便于测试与替换实现。
type Store interface {
	CreateBox(box domain.CoreBox) error
	GetBox(id string) (domain.CoreBox, bool)
	CreateApplication(app domain.SampleApplication) error
	GetApplication(id string) (domain.SampleApplication, bool)
	UpdateApplication(app domain.SampleApplication) error
	CreateIssuedRecord(record domain.IssuedRecord) error
	GetIssuedRecord(id string) (domain.IssuedRecord, bool)
	UpdateIssuedRecord(record domain.IssuedRecord) error
	GetAllApplications() []domain.SampleApplication
	GetRecordsByBoxID(boxID string) []domain.IssuedRecord
}

// Service 包含业务逻辑。
type Service struct {
	store Store
	mu    sync.Mutex
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

// CreateCoreBox 登记岩芯箱。
func (s *Service) CreateCoreBox(box domain.CoreBox) (domain.CoreBox, error) {
	if box.ID == "" {
		return domain.CoreBox{}, errors.New("box id is required")
	}
	if box.StartDepth >= box.EndDepth {
		return domain.CoreBox{}, errors.New("start_depth must be less than end_depth")
	}
	box.CreatedAt = time.Now()
	if err := s.store.CreateBox(box); err != nil {
		return domain.CoreBox{}, err
	}
	return box, nil
}

// SubmitApplication 提交取样申请，检查重叠等。
func (s *Service) SubmitApplication(app domain.SampleApplication) (domain.SampleApplication, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if app.ID == "" {
		return domain.SampleApplication{}, errors.New("application id is required")
	}
	if app.BoxID == "" {
		return domain.SampleApplication{}, errors.New("box_id is required")
	}
	if app.StartDepth >= app.EndDepth {
		return domain.SampleApplication{}, errors.New("start_depth must be less than end_depth")
	}

	// 检查岩芯箱是否存在
	box, ok := s.store.GetBox(app.BoxID)
	if !ok {
		return domain.SampleApplication{}, errors.New("box not found")
	}
	// 检查区间是否在箱子总区间内
	if app.StartDepth < box.StartDepth || app.EndDepth > box.EndDepth {
		return domain.SampleApplication{}, fmt.Errorf("interval [%v, %v] outside box range [%v, %v]", app.StartDepth, app.EndDepth, box.StartDepth, box.EndDepth)
	}

	// 待审核申请会预留完整区间；批准申请由发放记录中的未归还区间占用。
	apps := s.store.GetAllApplications()
	for _, existing := range apps {
		if existing.BoxID == app.BoxID && existing.Status == domain.StatusPending && intervalsOverlap(existing.StartDepth, existing.EndDepth, app.StartDepth, app.EndDepth) {
			return domain.SampleApplication{}, fmt.Errorf("interval overlaps with existing application %s", existing.ID)
		}
	}
	for _, record := range s.store.GetRecordsByBoxID(app.BoxID) {
		occupiedEnd := record.EndDepth - record.ReturnedLength
		if occupiedEnd > record.StartDepth && intervalsOverlap(record.StartDepth, occupiedEnd, app.StartDepth, app.EndDepth) {
			return domain.SampleApplication{}, fmt.Errorf("interval overlaps with issued record %s", record.ID)
		}
	}

	app.Status = domain.StatusPending
	app.CreatedAt = time.Now()
	if err := s.store.CreateApplication(app); err != nil {
		return domain.SampleApplication{}, err
	}
	return app, nil
}

// ApproveApplication 批准申请，发放样品。
func (s *Service) ApproveApplication(appID string) (*domain.IssuedRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	app, ok := s.store.GetApplication(appID)
	if !ok {
		return nil, errors.New("application not found")
	}
	if app.Status != domain.StatusPending {
		return nil, errors.New("application is not in pending status")
	}

	// 再次确认与已发放记录的未归还区间不重叠（防止并发等特殊情况）。
	// 归还按发放区间尾部向前释放，因此占用区间为 [StartDepth, EndDepth - ReturnedLength]，
	// 必须与 SubmitApplication / GetAvailableIntervals 保持一致，否则归还的尾段无法再次发放。
	approvedRecords := s.store.GetRecordsByBoxID(app.BoxID)
	for _, record := range approvedRecords {
		occupiedEnd := record.EndDepth - record.ReturnedLength
		if occupiedEnd > record.StartDepth && intervalsOverlap(record.StartDepth, occupiedEnd, app.StartDepth, app.EndDepth) {
			return nil, fmt.Errorf("interval overlaps with approved record %s", record.ID)
		}
	}

	// 更新申请状态
	now := time.Now()
	app.Status = domain.StatusApproved
	app.ApprovedAt = &now
	if err := s.store.UpdateApplication(app); err != nil {
		return nil, err
	}

	// 创建发放记录
	record := domain.IssuedRecord{
		ID:             "REC-" + app.ID,
		ApplicationID:  app.ID,
		BoxID:          app.BoxID,
		StartDepth:     app.StartDepth,
		EndDepth:       app.EndDepth,
		TotalLength:    app.EndDepth - app.StartDepth,
		ReturnedLength: 0,
		CreatedAt:      now,
	}
	if err := s.store.CreateIssuedRecord(record); err != nil {
		return nil, err
	}
	return &record, nil
}

// ReturnSample 归还样品，输入发放记录ID和归还长度。
func (s *Service) ReturnSample(recordID string, returnedLength float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if returnedLength <= 0 {
		return errors.New("returned_length must be positive")
	}
	record, ok := s.store.GetIssuedRecord(recordID)
	if !ok {
		return errors.New("record not found")
	}
	remaining := record.TotalLength - record.ReturnedLength
	if returnedLength > remaining {
		return fmt.Errorf("returned length %.2f exceeds remaining %.2f", returnedLength, remaining)
	}
	record.ReturnedLength += returnedLength
	return s.store.UpdateIssuedRecord(record)
}

// GetAvailableIntervals 计算岩芯箱当前可用深度区间。
func (s *Service) GetAvailableIntervals(boxID string) ([]domain.Interval, error) {
	box, ok := s.store.GetBox(boxID)
	if !ok {
		return nil, errors.New("box not found")
	}

	// 获取该箱所有发放记录（已批准，即已发放的）
	records := s.store.GetRecordsByBoxID(boxID)
	occupied := make([]domain.Interval, 0, len(records))
	for _, record := range records {
		occupiedEnd := record.EndDepth - record.ReturnedLength
		if occupiedEnd > record.StartDepth {
			occupied = append(occupied, domain.Interval{Start: record.StartDepth, End: occupiedEnd})
		}
	}
	for _, app := range s.store.GetAllApplications() {
		if app.BoxID == boxID && app.Status == domain.StatusPending {
			occupied = append(occupied, domain.Interval{Start: app.StartDepth, End: app.EndDepth})
		}
	}

	return subtractIntervals(box.StartDepth, box.EndDepth, occupied), nil
}

// intervalsOverlap 判断两个区间是否重叠。
func intervalsOverlap(aStart, aEnd, bStart, bEnd float64) bool {
	return aStart < bEnd && bStart < aEnd
}

// subtractIntervals 从总区间中减去一组已占用区间，返回可用区间列表。
func subtractIntervals(totalStart, totalEnd float64, occupied []domain.Interval) []domain.Interval {
	if len(occupied) == 0 {
		return []domain.Interval{{Start: totalStart, End: totalEnd}}
	}

	// 按起始排序
	sort.Slice(occupied, func(i, j int) bool {
		return occupied[i].Start < occupied[j].Start
	})

	var available []domain.Interval
	current := totalStart
	for _, interval := range occupied {
		if interval.Start > current {
			available = append(available, domain.Interval{Start: current, End: interval.Start})
		}
		if interval.End > current {
			current = interval.End
		}
		if current >= totalEnd {
			break
		}
	}
	if current < totalEnd {
		available = append(available, domain.Interval{Start: current, End: totalEnd})
	}
	return available
}
