package main

import (
	"fmt"
	"time"
)

// Convert 把 t 从 from 时区转换到 to 时区，返回转换后的时间。
func Convert(t time.Time, from, to string) (time.Time, error) {
	fl, err := time.LoadLocation(from)
	if err != nil {
		return time.Time{}, fmt.Errorf("源时区 %q: %w", from, err)
	}
	tl, err := time.LoadLocation(to)
	if err != nil {
		return time.Time{}, fmt.Errorf("目标时区 %q: %w", to, err)
	}
	// 先把 t 钉在源时区，再转到目标时区
	local := t.In(fl)
	return local.In(tl), nil
}

// NowIn 返回指定时区当前的时刻
func NowIn(zone string) (time.Time, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, err
	}
	return time.Now().In(loc), nil
}

// ListZones 返回一组常见时区名，方便挑
func ListZones() []string {
	return []string{
		"UTC", "Asia/Shanghai", "Asia/Tokyo", "Asia/Kolkata",
		"Europe/London", "Europe/Paris", "America/New_York",
		"America/Los_Angeles", "Australia/Sydney",
	}
}
