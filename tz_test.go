package main

import (
	"testing"
	"time"
)

func TestConvert(t *testing.T) {
	// 2026-01-01 12:00 UTC
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	got, err := Convert(base, "UTC", "Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	// 上海比 UTC 早 8 小时，所以本地钟点是 20:00，且挂在上海时区上
	sh, _ := time.LoadLocation("Asia/Shanghai")
	want := time.Date(2026, 1, 1, 20, 0, 0, 0, sh)
	if !got.Equal(want) {
		t.Errorf("转换后得到 %v，想要 %v", got, want)
	}
	if got.Location().String() != "Asia/Shanghai" {
		t.Errorf("时区不对: %v", got.Location())
	}
}

func TestConvertBadZone(t *testing.T) {
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	if _, err := Convert(base, "UTC", "Mars/Phobos"); err == nil {
		t.Error("非法时区该报错")
	}
}

func TestNowIn(t *testing.T) {
	now, err := NowIn("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	if now.Location().String() != "Asia/Shanghai" {
		t.Errorf("时区不对: %v", now.Location())
	}
}
