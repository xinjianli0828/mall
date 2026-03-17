package core

import (
	_ "embed"
	"fmt"
	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
	"github.com/sirupsen/logrus"
	"net"
	"strings"
)

//go:embed ip2region_v4.xdb
var addrDB []byte

var searcher *xdb.Searcher

func InitIP() {
	if len(addrDB) == 0 {
		logrus.Fatal("ip2region.xdb 文件未嵌入")
	}

	s, err := xdb.NewSearcher(nil, "", nil, addrDB)
	if err != nil {
		logrus.Fatalf("IP数据库加载失败: %v", err)
	}
	searcher = s
}

func GetAddr(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return "无效IP"
	}
	if parsed.IsPrivate() || parsed.IsLoopback() {
		return "内网地址"
	}

	region, err := searcher.SearchByStr(ip)
	if err != nil {
		logrus.Warnf("IP查询失败 %s: %v", ip, err)
		return "未知地区"
	}

	parts := strings.Split(region, "|")
	if len(parts) != 5 {
		logrus.Warnf("IP数据格式异常 %s: %s", ip, region)
		return region // 返回原始值兜底
	}

	country, province, city := parts[0], parts[2], parts[3]

	switch {
	case province != "0" && city != "0":
		return fmt.Sprintf("%s·%s", province, city)
	case country != "0" && province != "0":
		return fmt.Sprintf("%s·%s", country, province)
	case country != "0":
		return country
	default:
		return region
	}
}
