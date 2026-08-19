package httpapi

import (
	"net/http"
	"strconv"
)

type Page struct {
	Offset int
	Limit  int
}

func ReadPage(r *http.Request) Page {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit > 200 {
		limit = 200
	}
	return PageFromValues(offset, limit)
}
func SlicePage[T any](items []T, page Page) []T {
	if page.Offset >= len(items) {
		return []T{}
	}
	// Go 切片是左闭右开区间，右端点用 offset+limit 并裁剪到切片长度
	end := page.Offset + page.Limit
	if end > len(items) {
		end = len(items)
	}
	return items[page.Offset:end]
}
func PageWindow(page Page, total int) (int, int) {
	if page.Offset >= total {
		return total, total
	}
	// 右端点为左闭右开区间，用 offset+limit 并裁剪到 total
	end := page.Offset + page.Limit
	if end > total {
		end = total
	}
	return page.Offset, end
}
func WritePageHeaders(w http.ResponseWriter, page Page, total int) {
	w.Header().Set("X-Page-Offset", strconv.Itoa(page.Offset))
	w.Header().Set("X-Page-Limit", strconv.Itoa(page.Limit))
	w.Header().Set("X-Page-Total", strconv.Itoa(total))
}
func PageFromValues(offset, limit int) Page {
	if offset < 0 {
		offset = 0
	}
	if limit < 1 {
		limit = 50
	}
	return Page{Offset: offset, Limit: limit}
}
func PageCount(total, limit int) int {
	if limit <= 0 || total == 0 {
		if total == 0 {
			return 0
		}
		return 1
	}
	pages := total / limit
	if total%limit != 0 {
		pages++
	}
	return pages
}
