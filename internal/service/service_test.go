package service

import (
	"fmt"
	"sync"
	"testing"

	"coresample/internal/domain"
	"coresample/internal/store"
)

func TestSubmitApplicationOverlapRejected(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := NewService(memStore)

	// 创建箱子
	box := domain.CoreBox{ID: "BOX1", StartDepth: 0, EndDepth: 100}
	if _, err := svc.CreateCoreBox(box); err != nil {
		t.Fatalf("failed to create box: %v", err)
	}

	// 提交第一个申请
	app1 := domain.SampleApplication{ID: "APP1", BoxID: "BOX1", StartDepth: 20, EndDepth: 30}
	if _, err := svc.SubmitApplication(app1); err != nil {
		t.Fatalf("failed to submit app1: %v", err)
	}

	// 提交重叠申请，应失败
	app2 := domain.SampleApplication{ID: "APP2", BoxID: "BOX1", StartDepth: 25, EndDepth: 35}
	if _, err := svc.SubmitApplication(app2); err == nil {
		t.Fatal("expected error for overlapping application, got nil")
	}

	// 提交不重叠申请，应成功
	app3 := domain.SampleApplication{ID: "APP3", BoxID: "BOX1", StartDepth: 40, EndDepth: 50}
	if _, err := svc.SubmitApplication(app3); err != nil {
		t.Fatalf("expected success for non-overlapping application, got %v", err)
	}
}

func TestAdjacentPendingApplicationsAccepted(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := NewService(memStore)

	if _, err := svc.CreateCoreBox(domain.CoreBox{ID: "BOX1", StartDepth: 0, EndDepth: 100}); err != nil {
		t.Fatalf("failed to create box: %v", err)
	}

	// 第一个待审核申请占用 [20, 30]。
	if _, err := svc.SubmitApplication(domain.SampleApplication{ID: "APP1", BoxID: "BOX1", StartDepth: 20, EndDepth: 30}); err != nil {
		t.Fatalf("failed to submit app1: %v", err)
	}

	// 相邻区间 [30, 40] 仅在端点相接，不构成重叠，应被接受。
	if _, err := svc.SubmitApplication(domain.SampleApplication{ID: "APP2", BoxID: "BOX1", StartDepth: 30, EndDepth: 40}); err != nil {
		t.Fatalf("expected adjacent application to be accepted, got %v", err)
	}

	// 另一侧相邻 [10, 20] 同样应被接受。
	if _, err := svc.SubmitApplication(domain.SampleApplication{ID: "APP3", BoxID: "BOX1", StartDepth: 10, EndDepth: 20}); err != nil {
		t.Fatalf("expected adjacent application to be accepted, got %v", err)
	}

	// 零长度相接仍属重叠的边界保护：[30, 30] 非法（start>=end），由参数校验拦截。
	if _, err := svc.SubmitApplication(domain.SampleApplication{ID: "APP4", BoxID: "BOX1", StartDepth: 30, EndDepth: 30}); err == nil {
		t.Fatal("expected error for zero-length interval, got nil")
	}
}

func TestApproveApplicationStateTransition(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := NewService(memStore)

	box := domain.CoreBox{ID: "BOX1", StartDepth: 0, EndDepth: 100}
	if _, err := svc.CreateCoreBox(box); err != nil {
		t.Fatalf("failed to create box: %v", err)
	}

	app := domain.SampleApplication{ID: "APP1", BoxID: "BOX1", StartDepth: 20, EndDepth: 30}
	if _, err := svc.SubmitApplication(app); err != nil {
		t.Fatalf("failed to submit app: %v", err)
	}

	// 批准
	record, err := svc.ApproveApplication("APP1")
	if err != nil {
		t.Fatalf("failed to approve: %v", err)
	}
	if record == nil {
		t.Fatal("expected record, got nil")
	}

	// 再次批准应失败
	if _, err := svc.ApproveApplication("APP1"); err == nil {
		t.Fatal("expected error when approving again, got nil")
	}

	// 查询申请状态
	storedApp, ok := memStore.GetApplication("APP1")
	if !ok {
		t.Fatal("application not found")
	}
	if storedApp.Status != domain.StatusApproved {
		t.Fatalf("expected status approved, got %s", storedApp.Status)
	}
}

func TestReturnSampleCannotExceedTotal(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := NewService(memStore)

	box := domain.CoreBox{ID: "BOX1", StartDepth: 0, EndDepth: 100}
	if _, err := svc.CreateCoreBox(box); err != nil {
		t.Fatalf("failed to create box: %v", err)
	}

	app := domain.SampleApplication{ID: "APP1", BoxID: "BOX1", StartDepth: 20, EndDepth: 30}
	if _, err := svc.SubmitApplication(app); err != nil {
		t.Fatalf("failed to submit app: %v", err)
	}

	record, err := svc.ApproveApplication("APP1")
	if err != nil {
		t.Fatalf("failed to approve: %v", err)
	}

	// 归还5，成功
	if err := svc.ReturnSample(record.ID, 5); err != nil {
		t.Fatalf("expected success for return 5, got %v", err)
	}

	// 再归还5，成功（剩余5）
	if err := svc.ReturnSample(record.ID, 5); err != nil {
		t.Fatalf("expected success for return 5 more, got %v", err)
	}

	// 再归还任意正数，失败（超过总量10）
	if err := svc.ReturnSample(record.ID, 0.1); err == nil {
		t.Fatal("expected error when exceeding total, got nil")
	}

	// 检查记录剩余长度
	updatedRecord, ok := memStore.GetIssuedRecord(record.ID)
	if !ok {
		t.Fatal("record not found")
	}
	if updatedRecord.ReturnedLength != 10 {
		t.Fatalf("expected returned_length=10, got %v", updatedRecord.ReturnedLength)
	}
}

func TestAvailableIntervals(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := NewService(memStore)

	box := domain.CoreBox{ID: "BOX1", StartDepth: 0, EndDepth: 100}
	if _, err := svc.CreateCoreBox(box); err != nil {
		t.Fatalf("failed to create box: %v", err)
	}

	// 提交并批准两个不重叠申请
	app1 := domain.SampleApplication{ID: "APP1", BoxID: "BOX1", StartDepth: 10, EndDepth: 20}
	if _, err := svc.SubmitApplication(app1); err != nil {
		t.Fatalf("failed to submit app1: %v", err)
	}
	if _, err := svc.ApproveApplication("APP1"); err != nil {
		t.Fatalf("failed to approve app1: %v", err)
	}

	app2 := domain.SampleApplication{ID: "APP2", BoxID: "BOX1", StartDepth: 50, EndDepth: 60}
	if _, err := svc.SubmitApplication(app2); err != nil {
		t.Fatalf("failed to submit app2: %v", err)
	}
	if _, err := svc.ApproveApplication("APP2"); err != nil {
		t.Fatalf("failed to approve app2: %v", err)
	}

	// 查询可用区间
	intervals, err := svc.GetAvailableIntervals("BOX1")
	if err != nil {
		t.Fatalf("failed to get available intervals: %v", err)
	}

	expected := []domain.Interval{
		{Start: 0, End: 10},
		{Start: 20, End: 50},
		{Start: 60, End: 100},
	}

	if len(intervals) != len(expected) {
		t.Fatalf("expected %d intervals, got %d", len(expected), len(intervals))
	}
	for i := range expected {
		if intervals[i] != expected[i] {
			t.Errorf("interval %d mismatch: expected %v, got %v", i, expected[i], intervals[i])
		}
	}
}

func TestReturnedTailBecomesAvailableAndCanBeRequestedAgain(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := NewService(memStore)
	if _, err := svc.CreateCoreBox(domain.CoreBox{ID: "BOX1", StartDepth: 0, EndDepth: 100}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SubmitApplication(domain.SampleApplication{ID: "APP1", BoxID: "BOX1", StartDepth: 20, EndDepth: 30}); err != nil {
		t.Fatal(err)
	}
	record, err := svc.ApproveApplication("APP1")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ReturnSample(record.ID, 4); err != nil {
		t.Fatal(err)
	}

	intervals, err := svc.GetAvailableIntervals("BOX1")
	if err != nil {
		t.Fatal(err)
	}
	expected := []domain.Interval{{Start: 0, End: 20}, {Start: 26, End: 100}}
	if len(intervals) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, intervals)
	}
	for i := range expected {
		if intervals[i] != expected[i] {
			t.Fatalf("expected %v, got %v", expected, intervals)
		}
	}
	if _, err := svc.SubmitApplication(domain.SampleApplication{ID: "APP2", BoxID: "BOX1", StartDepth: 26, EndDepth: 30}); err != nil {
		t.Fatalf("returned tail should be requestable: %v", err)
	}
	if _, err := svc.ApproveApplication("APP2"); err != nil {
		t.Fatalf("returned tail application should be approvable: %v", err)
	}
}

func TestPendingApplicationReservesItsInterval(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := NewService(memStore)
	if _, err := svc.CreateCoreBox(domain.CoreBox{ID: "BOX1", StartDepth: 0, EndDepth: 100}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SubmitApplication(domain.SampleApplication{ID: "APP1", BoxID: "BOX1", StartDepth: 20, EndDepth: 30}); err != nil {
		t.Fatal(err)
	}
	intervals, err := svc.GetAvailableIntervals("BOX1")
	if err != nil {
		t.Fatal(err)
	}
	expected := []domain.Interval{{Start: 0, End: 20}, {Start: 30, End: 100}}
	if len(intervals) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, intervals)
	}
	for i := range expected {
		if intervals[i] != expected[i] {
			t.Fatalf("expected %v, got %v", expected, intervals)
		}
	}
}

func TestConcurrentOverlappingApplicationsRemainExclusive(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := NewService(memStore)
	if _, err := svc.CreateCoreBox(domain.CoreBox{ID: "BOX1", StartDepth: 0, EndDepth: 100}); err != nil {
		t.Fatal(err)
	}

	const workers = 20
	start := make(chan struct{})
	results := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, err := svc.SubmitApplication(domain.SampleApplication{ID: fmt.Sprintf("APP-%02d", i), BoxID: "BOX1", StartDepth: 20, EndDepth: 30})
			results <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected exactly one accepted application, got %d", successes)
	}
}

func TestConcurrentReturnsCannotExceedIssuedLength(t *testing.T) {
	memStore := store.NewMemoryStore()
	svc := NewService(memStore)
	if _, err := svc.CreateCoreBox(domain.CoreBox{ID: "BOX1", StartDepth: 0, EndDepth: 10}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SubmitApplication(domain.SampleApplication{ID: "APP1", BoxID: "BOX1", StartDepth: 0, EndDepth: 5}); err != nil {
		t.Fatal(err)
	}
	record, err := svc.ApproveApplication("APP1")
	if err != nil {
		t.Fatal(err)
	}

	const workers = 12
	start := make(chan struct{})
	results := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- svc.ReturnSample(record.ID, 1)
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 5 {
		t.Fatalf("expected 5 successful returns, got %d", successes)
	}
	updated, ok := memStore.GetIssuedRecord(record.ID)
	if !ok || updated.ReturnedLength != 5 {
		t.Fatalf("expected returned length 5, got %+v", updated)
	}
}
