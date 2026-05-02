package file

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	searchName   string
	searchSize   string
	searchType   string
	searchAfter  string
	searchBefore string
	searchMaxDepth int
)

var searchCmd = &cobra.Command{
	Use:   "search [path...]",
	Short: "搜索文件",
	Long:  `搜索文件，支持按名称、大小、类型、日期等条件筛选。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		paths := args
		if len(paths) == 0 {
			paths = []string{"."}
		}

		sizeFilter, err := parseSizeFilter(searchSize)
		if err != nil {
			return fmt.Errorf("大小过滤器格式错误: %w", err)
		}

		afterTime, err := parseTime(searchAfter)
		if err != nil {
			return fmt.Errorf("after 日期格式错误: %w", err)
		}
		beforeTime, err := parseTime(searchBefore)
		if err != nil {
			return fmt.Errorf("before 日期格式错误: %w", err)
		}

		typeFilter := ""
		if searchType != "" {
			if !strings.HasPrefix(searchType, ".") {
				typeFilter = "." + searchType
			} else {
				typeFilter = searchType
			}
		}

		var results []string
		count := 0
		for _, path := range paths {
			found, err := searchPath(path, searchName, sizeFilter, typeFilter, afterTime, beforeTime, searchMaxDepth)
			if err != nil {
				return fmt.Errorf("搜索 %s 失败: %w", path, err)
			}
			results = append(results, found...)
			count += len(found)
		}

		if count == 0 {
			fmt.Println("未找到匹配的文件")
			return nil
		}

		sort.Strings(results)
		for _, r := range results {
			fmt.Println(r)
		}
		fmt.Printf("\n找到 %d 个文件\n", count)
		return nil
	},
}

func init() {
	searchCmd.Flags().StringVarP(&searchName, "name", "n", "", "文件名匹配（支持 glob）")
	searchCmd.Flags().StringVarP(&searchSize, "size", "s", "", "大小过滤器（如 >1MB, <500KB, ==100B）")
	searchCmd.Flags().StringVarP(&searchType, "type", "t", "", "文件扩展名（不含 .，如 go, txt）")
	searchCmd.Flags().StringVar(&searchAfter, "after", "", "修改时间在此之后（YYYY-MM-DD）")
	searchCmd.Flags().StringVar(&searchBefore, "before", "", "修改时间在此之前（YYYY-MM-DD）")
	searchCmd.Flags().IntVarP(&searchMaxDepth, "maxdepth", "m", 0, "最大搜索深度（0=无限制）")
}

type sizeFilter struct {
	op   string
	size int64
}

func parseSizeFilter(s string) (*sizeFilter, error) {
	if s == "" {
		return nil, nil
	}
	var op string
	var sizeStr string
	switch {
	case strings.HasPrefix(s, ">="):
		op = ">="
		sizeStr = s[2:]
	case strings.HasPrefix(s, "<="):
		op = "<="
		sizeStr = s[2:]
	case strings.HasPrefix(s, ">"):
		op = ">"
		sizeStr = s[1:]
	case strings.HasPrefix(s, "<"):
		op = "<"
		sizeStr = s[1:]
	case strings.HasPrefix(s, "=="):
		op = "=="
		sizeStr = s[2:]
	default:
		op = "=="
		sizeStr = s
	}
	size, err := parseSize(sizeStr)
	if err != nil {
		return nil, fmt.Errorf("无效大小值 %q: %w", s, err)
	}
	return &sizeFilter{op: op, size: size}, nil
}

func parseSize(s string) (int64, error) {
	s = strings.TrimSpace(s)
	multipliers := map[string]int64{
		"B":  1,
		"KB": 1024,
		"MB": 1024 * 1024,
		"GB": 1024 * 1024 * 1024,
	}
	for suffix, mult := range multipliers {
		if strings.HasSuffix(s, suffix) {
			num := strings.TrimSuffix(s, suffix)
			val, err := strconv.ParseFloat(num, 64)
			if err != nil {
				return 0, fmt.Errorf("无法解析数字 %q", num)
			}
			return int64(val * float64(mult)), nil
		}
	}
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("无法解析大小 %q", s)
	}
	return val, nil
}

func parseTime(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.Parse("2006-01-02", s)
}

func (f *sizeFilter) match(size int64) bool {
	if f == nil {
		return true
	}
	switch f.op {
	case ">":
		return size > f.size
	case "<":
		return size < f.size
	case ">=":
		return size >= f.size
	case "<=":
		return size <= f.size
	case "==":
		return size == f.size
	}
	return false
}

func searchPath(path, name string, sizeFilter *sizeFilter, typeFilter string, after, before time.Time, maxDepth int) ([]string, error) {
	var results []string

	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		// Single file check
		if matchFile(info.Name(), name, typeFilter, sizeFilter.match(info.Size()), info.ModTime(), after, before) {
			results = append(results, path)
		}
		return results, nil
	}

	return walkFiltered(path, "", 0, maxDepth, func(rel string, full string, info os.FileInfo) bool {
		if !matchFile(info.Name(), name, typeFilter, sizeFilter.match(info.Size()), info.ModTime(), after, before) {
			return false
		}
		results = append(results, full)
		return true
	})
}

func matchFile(name, namePattern, typeFilter string, sizeMatch bool, mtime time.Time, after, before time.Time) bool {
	// Name filter on base filename only
	if namePattern != "" {
		matched, _ := filepath.Match(namePattern, name)
		if !matched {
			return false
		}
	}

	// Type filter
	if typeFilter != "" {
		ext := filepath.Ext(name)
		if ext != typeFilter {
			return false
		}
	}

	// Size filter is already pre-evaluated
	if !sizeMatch {
		return false
	}

	// Time filters
	if !after.IsZero() && !mtime.After(after) {
		return false
	}
	if !before.IsZero() && !mtime.Before(before) {
		return false
	}

	return true
}

type walkFn func(rel, full string, info os.FileInfo) bool

func walkFiltered(start, prefix string, depth, maxDepth int, fn walkFn) ([]string, error) {
	entries, err := os.ReadDir(start)
	if err != nil {
		return nil, err
	}
	var results []string
	for _, entry := range entries {
		name := entry.Name()
		full := filepath.Join(start, name)
		rel := prefix + name
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if fn(rel, full, info) {
			results = append(results, full)
		}
		if entry.IsDir() {
			if maxDepth == 0 || depth < maxDepth {
				found, err := walkFiltered(full, rel+"/", depth+1, maxDepth, fn)
				if err != nil {
					return nil, err
				}
				results = append(results, found...)
			}
		}
	}
	return results, nil
}
