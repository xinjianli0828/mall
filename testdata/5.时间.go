package main

import (
	"encoding/json"
	"fmt"
	"time"
)

const TimeFormat = "2006-01-02 15:04:05"

type LocalTime time.Time

func (t *LocalTime) UnmarshalJSON(data []byte) (err error) {
	// 空值不进行解析
	if len(data) == 2 {
		*t = LocalTime(time.Time{})
		return
	}

	// 指定解析的格式
	now, err := time.Parse(`"`+TimeFormat+`"`, string(data))
	*t = LocalTime(now.Local().Add(-8 * time.Hour))
	return
}
func (t LocalTime) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, len(TimeFormat)+2)
	b = append(b, '"')
	b = time.Time(t).AppendFormat(b, TimeFormat)
	b = append(b, '"')
	return b, nil
}
func main() {
	var s = "\"2025-03-06 22:22:22\""
	var date LocalTime
	err := json.Unmarshal([]byte(s), &date)
	fmt.Println(err)
	fmt.Println(time.Time(date))

	byteData, _ := json.Marshal(date)
	fmt.Println(string(byteData))
}
