package database

import (
	"testing"
	"time"
)

func TestTimestamp_ToTime(t *testing.T) {
	now := time.Now()
	ts := NewTimestamp(now)
	got := ts.ToTime()
	if got.UnixMilli() != now.UnixMilli() {
		t.Errorf("ToTime() = %v, want %v", got.UnixMilli(), now.UnixMilli())
	}
}

func TestTimestamp_Zero(t *testing.T) {
	var ts Timestamp
	if ts != 0 {
		t.Error("zero Timestamp should be 0")
	}
	if !ts.ToTime().IsZero() {
		t.Error("zero Timestamp.ToTime() should be zero time")
	}
}
