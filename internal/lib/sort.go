package lib

import (
	"regexp"
	"sort"
	"strconv"
)

func SortAndPrint(keys []string) []string {
	sort.Strings(keys)
	return keys
}

func NaturalSortAndReturn(keys []string) []string {
	sort.Slice(keys, func(i, j int) bool {
		return extractNumber(keys[i]) < extractNumber(keys[j])
	})
	return keys
}

// 抽取檔名裡面的數字
func extractNumber(s string) int {
	re := regexp.MustCompile(`/(\d+)\.mp4`)
	match := re.FindStringSubmatch(s)
	if len(match) > 1 {
		num, _ := strconv.Atoi(match[1])
		return num
	}
	return 0
}
