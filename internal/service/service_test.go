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

// TestUnreturnedSegmentRemainsProtectedAtApprove 验证归还尾段后，未归还的区段在批准阶段仍受保护。
// SubmitApplication 已在提交阶段拦截与未归还区段的重叠，这里通过直接写入待审核申请来专门覆盖批准阶段的占用判断。
func TestUnreturnedSegmentRemainsProtectedAtApprove(t *testing.T) {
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
	// 归还 4，未归还区段为 [20,26]，归还的尾段为 [26,30]。
	if err := svc.ReturnSample(record.ID, 4); err != nil {
		t.Fatal(err)
	}

	// 直接写入一条与未归还区段 [20,26] 重叠的待审核申请，绕过提交阶段的拦截，专门验证批准阶段。
	overlapping := domain.SampleApplication{ID: "APPX", BoxID: "BOX1", StartDepth: 22, EndDepth: 28, Status: domain.StatusPending}
	if err := memStore.CreateApplication(overlapping); err != nil {
		t.Fatalf("seed overlapping application: %v", err)
	}
	if _, err := svc.ApproveApplication("APPX"); err == nil {
		t.Fatal("expected approval overlapping unreturned segment to be rejected, got nil")
	}

	// 直接写入一条落在归还尾段 [26,30] 内的待审核申请，验证其可被批准。
	available := domain.SampleApplication{ID: "APPY", BoxID: "BOX1", StartDepth: 26, EndDepth: 30, Status: domain.StatusPending}
	if err := memStore.CreateApplication(available); err != nil {
		t.Fatalf("seed available application: %v", err)
	}
	if _, err := svc.ApproveApplication("APPY"); err != nil {
		t.Fatalf("expected approval within returned tail to succeed, got %v", err)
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
