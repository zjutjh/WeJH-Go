package graduate

import (
	"fmt"
	"strconv"
	"strings"
)

// TermItem 表示对外返回的单个标准学期项。
type TermItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsCurrent bool   `json:"isCurrent"`
	Year      string `json:"year"`
	Term      string `json:"term"`
}

// TermsInfo 表示 GET /api/func/terms/info 的 data 结构。
type TermsInfo struct {
	CurrentTermID string     `json:"currentTermId"`
	Terms         []TermItem `json:"terms"`
}

const defaultRecentYears = 5

func parseAcademicYear(yearStr string) (int, error) {
	s := strings.TrimSpace(yearStr)
	if len(s) != 4 {
		return 0, fmt.Errorf("%w: year must be 4 digits", ErrInvalidParam)
	}
	y, err := strconv.Atoi(s)
	if err != nil || y < 1900 || y > 2999 {
		return 0, fmt.Errorf("%w: invalid year", ErrInvalidParam)
	}
	return y, nil
}

// normalizeTermInput 将本科/配置中的学期标识映射为标准学期序号（1=上/秋，2=下/春，3=短/夏）。
// 其中 "3"/"12"/"16" 为正方教务编码（上/下/短），"1"/"2" 为兼容简写。
func normalizeTermInput(term string) (int, error) {
	switch strings.TrimSpace(term) {
	case "上", "3", "1":
		return 1, nil
	case "下", "12", "2":
		return 2, nil
	case "短", "16":
		return 3, nil
	default:
		return 0, fmt.Errorf("%w: unsupported term value", ErrInvalidParam)
	}
}

func parseTermID(termID string) (int, int, error) {
	s := strings.TrimSpace(termID)
	if len(s) != 5 {
		return 0, 0, fmt.Errorf("%w: termId must be 5 digits", ErrInvalidParam)
	}
	y, err := parseAcademicYear(s[:4])
	if err != nil {
		return 0, 0, err
	}
	switch s[4] {
	case '1':
		return y, 1, nil
	case '2':
		return y, 2, nil
	case '3':
		return y, 3, nil
	default:
		return 0, 0, fmt.Errorf("%w: termId suffix must be 1, 2 or 3", ErrInvalidParam)
	}
}

func termLabel(termNum int) string {
	switch termNum {
	case 1:
		return "上"
	case 2:
		return "下"
	case 3:
		return "短"
	default:
		return ""
	}
}

func formatTermName(year, termNum int) string {
	switch termNum {
	case 1:
		return fmt.Sprintf("%02d年秋季学期", year%100)
	case 2:
		return fmt.Sprintf("%02d年春季学期", (year+1)%100)
	case 3:
		return fmt.Sprintf("%02d年夏季学期", (year+1)%100)
	default:
		return ""
	}
}

// TermNameFromID 根据 5 位学期代码（如 "20252"）生成展示名（如 "26年春季学期"）。
func TermNameFromID(termID string) string {
	y, t, err := parseTermID(termID)
	if err != nil {
		return ""
	}
	return formatTermName(y, t)
}

// BuildRecentTerms 基于当前学年与学期，按时间倒序生成近 years 学年的标准学期列表。
func BuildRecentTerms(curYear, curTerm string, years int) (*TermsInfo, error) {
	y, t, err := parseYearAndTerm(curYear, curTerm)
	if err != nil {
		return nil, err
	}
	if years <= 0 {
		years = defaultRecentYears
	}

	total := years * 3
	terms := make([]TermItem, 0, total)
	currentID := fmt.Sprintf("%04d%d", y, t)

	cy, ct := y, t
	for i := 0; i < total; i++ {
		id := fmt.Sprintf("%04d%d", cy, ct)
		terms = append(terms, TermItem{
			ID:        id,
			Name:      formatTermName(cy, ct),
			IsCurrent: i == 0,
			Year:      fmt.Sprintf("%04d", cy),
			Term:      termLabel(ct),
		})
		ct--
		if ct == 0 {
			ct = 3
			cy--
		}
	}

	return &TermsInfo{
		CurrentTermID: currentID,
		Terms:         terms,
	}, nil
}

func parseYearAndTerm(year, term string) (int, int, error) {
	y, err := parseAcademicYear(year)
	if err != nil {
		return 0, 0, err
	}
	t, err := normalizeTermInput(term)
	if err != nil {
		return 0, 0, err
	}
	return y, t, nil
}

// ResolveTermID 解析并校验单个学期标识：优先使用 termID，缺省时由 year + term 映射生成。
func ResolveTermID(termID, year, term string) (string, error) {
	id := strings.TrimSpace(termID)
	if id != "" {
		y, t, err := parseTermID(id)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%04d%d", y, t), nil
	}
	if strings.TrimSpace(year) == "" || strings.TrimSpace(term) == "" {
		return "", fmt.Errorf("%w: termId or year+term is required", ErrInvalidParam)
	}
	y, t, err := parseYearAndTerm(year, term)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%04d%d", y, t), nil
}

// ValidateTermIDs 校验并规范化逗号分隔的多个学期代码；空串表示查询全部学期。
func ValidateTermIDs(termIDs string) (string, error) {
	trimmed := strings.TrimSpace(termIDs)
	if trimmed == "" {
		return "", nil
	}
	parts := strings.Split(trimmed, ",")
	normalized := make([]string, 0, len(parts))
	for _, p := range parts {
		y, t, err := parseTermID(p)
		if err != nil {
			return "", err
		}
		normalized = append(normalized, fmt.Sprintf("%04d%d", y, t))
	}
	return strings.Join(normalized, ","), nil
}
