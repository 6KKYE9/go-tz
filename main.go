package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "list" {
		for _, z := range ListZones() {
			fmt.Println(z)
		}
		return
	}
	if len(os.Args) == 2 {
		now, err := NowIn(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(now.Format("2006-01-02 15:04:05 MST"))
		return
	}
	if len(os.Args) == 4 {
		from, to, when := os.Args[1], os.Args[2], os.Args[3]
		t, err := time.Parse("2006-01-02T15:04", when)
		if err != nil {
			fmt.Fprintln(os.Stderr, "时间用 2006-01-02T15:04 这种格式")
			os.Exit(1)
		}
		out, err := Convert(t, from, to)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out.Format("2006-01-02 15:04 MST"))
		return
	}
	fmt.Fprintln(os.Stderr, "用法:")
	fmt.Fprintln(os.Stderr, "  tz list                      列出常见时区")
	fmt.Fprintln(os.Stderr, "  tz <时区>                    显示该时区现在时间")
	fmt.Fprintln(os.Stderr, "  tz <从> <到> <时间>          转换时间(2006-01-02T15:04)")
	os.Exit(2)
}
