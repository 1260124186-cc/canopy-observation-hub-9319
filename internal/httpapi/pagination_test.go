package httpapi

import "testing"

func TestSlicePageIncludesRequestedLimit(t *testing.T) {
	items := []string{"a", "b", "c", "d"}
	page := SlicePage(items, PageFromValues(1, 2))
	if len(page) != 2 || page[0] != "b" || page[1] != "c" {
		t.Fatalf("unexpected page: %#v", page)
	}
}

// 每页从 offset 开始准确返回 limit 条
func TestSlicePageReturnsExactLimit(t *testing.T) {
	items := []string{"a", "b", "c", "d", "e", "f"}
	// offset=0,limit=2 应返回 2 条
	page := SlicePage(items, PageFromValues(0, 2))
	if len(page) != 2 || page[0] != "a" || page[1] != "b" {
		t.Fatalf("first page: %#v", page)
	}
	// offset=2,limit=2 应返回 2 条，从第三条开始
	page = SlicePage(items, PageFromValues(2, 2))
	if len(page) != 2 || page[0] != "c" || page[1] != "d" {
		t.Fatalf("second page: %#v", page)
	}
}

// 最后一页不足 limit 时返回剩余记录，不越界
func TestSlicePageLastPageTruncatesWithoutOverflow(t *testing.T) {
	items := []string{"a", "b", "c", "d", "e"}
	// offset=4,limit=2 但只剩 1 条，应返回 1 条且不 panic
	page := SlicePage(items, PageFromValues(4, 2))
	if len(page) != 1 || page[0] != "e" {
		t.Fatalf("tail page: %#v", page)
	}
	// offset=3,limit=2 剩 2 条，恰好返回 2 条
	page = SlicePage(items, PageFromValues(3, 2))
	if len(page) != 2 || page[0] != "d" || page[1] != "e" {
		t.Fatalf("full tail page: %#v", page)
	}
}

// offset 超出范围返回空切片
func TestSlicePageOffsetBeyondRange(t *testing.T) {
	items := []string{"a", "b", "c"}
	if page := SlicePage(items, PageFromValues(3, 2)); len(page) != 0 {
		t.Fatalf("beyond range: %#v", page)
	}
	// offset 等于长度也返回空
	if page := SlicePage(items, PageFromValues(len(items), 2)); len(page) != 0 {
		t.Fatalf("equal range: %#v", page)
	}
}

// PageWindow 与 SlicePage 保持一致的左闭右开边界
func TestPageWindowMatchesSliceBounds(t *testing.T) {
	total := 5
	// offset=4,limit=2：剩余 1 条，窗口为 [4,5)
	start, end := PageWindow(PageFromValues(4, 2), total)
	if start != 4 || end != 5 {
		t.Fatalf("tail window: start=%d end=%d", start, end)
	}
	// offset=3,limit=2：恰好 2 条，窗口为 [3,5)
	start, end = PageWindow(PageFromValues(3, 2), total)
	if start != 3 || end != 5 {
		t.Fatalf("full tail window: start=%d end=%d", start, end)
	}
	// offset 超出范围，窗口退化为 [total,total)
	start, end = PageWindow(PageFromValues(total, 2), total)
	if start != total || end != total {
		t.Fatalf("beyond window: start=%d end=%d", start, end)
	}
}

// page_count 与 limit 配合可覆盖全部记录
func TestPageCountCoversAllRecords(t *testing.T) {
	// 5 条、limit=2：应分为 3 页 (2,2,1)
	if got := PageCount(5, 2); got != 3 {
		t.Fatalf("count(5,2)=%d want 3", got)
	}
	// 4 条、limit=2：恰好 2 页
	if got := PageCount(4, 2); got != 2 {
		t.Fatalf("count(4,2)=%d want 2", got)
	}
	// 0 条返回 0 页
	if got := PageCount(0, 2); got != 0 {
		t.Fatalf("count(0,2)=%d want 0", got)
	}
}
