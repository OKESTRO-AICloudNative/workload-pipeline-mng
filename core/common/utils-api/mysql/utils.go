package db

import (
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConvTime(argTime string) time.Time {

	timeLayout := "2006-01-02 15:04:05"

	tmpTime := strings.Replace(argTime, "_", " ", -1)

	//timeLoc, _ := time.LoadLocation("Asia/Seoul")
	// ret, _ := time.ParseInLocation(timeLayout, tmpTime, timeLoc)

	ret, _ := time.Parse(timeLayout, tmpTime)

	return ret
}

func GetTimeAndFormat(types string) string {

	var ret string

	now := time.Now()

	switch types {
	case "second":
		ret = now.Format("2006-01-02 15:04:05")
	case "millisecond":
		ret = now.Format("2006-01-02 15:04:05.999")

	default:
		ret = now.Format("2006-01-02 15:04:05")
	}

	return ret
}
