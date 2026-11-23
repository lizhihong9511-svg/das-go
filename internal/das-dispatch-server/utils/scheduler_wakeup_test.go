package utils

import (
	"testing"
	"time"
)

// TestScheduleWakeUp 验证主循环空闲睡眠期间新增的任务能被立即唤醒执行
func TestScheduleWakeUp(t *testing.T) {
	s := GetScheduler()

	// 让调度循环先进入空闲睡眠（堆为空时会睡很久）
	time.Sleep(200 * time.Millisecond)

	done := make(chan struct{})
	start := time.Now()
	s.Schedule("wakeup-test", 50*time.Millisecond, func() { close(done) })

	select {
	case <-done:
		if cost := time.Since(start); cost > 2*time.Second {
			t.Fatalf("任务执行过晚: %v", cost)
		}
		t.Logf("任务按时执行: %v", time.Since(start))
	case <-time.After(3 * time.Second):
		t.Fatal("任务未被唤醒执行，唤醒信号失效")
	}
}
