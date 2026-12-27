package graduate

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// --- 上游 Funnel 原始响应结构体（snake_case） ---

// FunnelLoginData 对应 POST /student/graduate/login 的 data。
type FunnelLoginData struct {
	SessionID   string `json:"sessionId"`
	StudentID   string `json:"studentID"`
	StudentName string `json:"studentName"`
}

// FunnelTableInfo 对应 POST /student/graduate/table 的 data.info。
type FunnelTableInfo struct {
	Name      string `json:"Name"`
	ClassName string `json:"ClassName"`
}

// FunnelLessonItem 对应 POST /student/graduate/table 的 data.lessonsTable 项。
type FunnelLessonItem struct {
	LessonID       string `json:"lesson_id"`
	Sections       string `json:"sections"`
	LessonName     string `json:"lesson_name"`
	Campus         string `json:"campus"`
	LessonPlace    string `json:"lesson_place"`
	TeacherName    string `json:"teacher_name"`
	ClassName      string `json:"class_name"`
	Weekday        string `json:"weekday"`
	Week           string `json:"week"`
	LessonHours    string `json:"lesson_hours"`
	Credits        string `json:"credits"`
	TeachingMethod string `json:"teaching_method"`
}

// FunnelTableData 对应 POST /student/graduate/table 的 data。
type FunnelTableData struct {
	Info         FunnelTableInfo    `json:"info"`
	LessonsTable []FunnelLessonItem `json:"lessonsTable"`
}

// FunnelScoreItem 对应 POST /student/graduate/score 的 data 数组项。
type FunnelScoreItem struct {
	ID         string   `json:"id"`
	TermID     string   `json:"term_id"`
	CourseCode string   `json:"course_code"`
	CourseName string   `json:"course_name"`
	ScoreType  string   `json:"score_type"`
	CourseType string   `json:"course_type"`
	Credits    *float64 `json:"credits"`
	ExamType   string   `json:"exam_type"`
	Score      string   `json:"score"`
	GradePoint *float64 `json:"grade_point"`
	Passed     *bool    `json:"passed"`
}

// FunnelExamItem 对应 POST /student/graduate/exam 的 data 数组项。
type FunnelExamItem struct {
	LessonID   string   `json:"lesson_id"`
	LessonName string   `json:"lesson_name"`
	ExamNumber string   `json:"exam_number"`
	ExamType   string   `json:"exam_type"`
	ExamTime   string   `json:"exam_time"`
	ExamPlace  string   `json:"exam_place"`
	ExamPlaces []string `json:"exam_places"`
	Campus     string   `json:"campus"`
}

// --- 对外标准 DTO（camelCase） ---

// TableInfoDTO 保留 PascalCase 以兼容现有前端课表结构。
type TableInfoDTO struct {
	Name      string `json:"Name"`
	ClassName string `json:"ClassName"`
}

// LessonDTO 为对外标准化的研究生课表项。
type LessonDTO struct {
	ID           string `json:"id"`
	LessonName   string `json:"lessonName"`
	ClassName    string `json:"className"`
	ClassID      string `json:"classID"`
	TeacherName  string `json:"teacherName"`
	Campus       string `json:"campus"`
	LessonPlace  string `json:"lessonPlace"`
	PlaceID      string `json:"placeID"`
	Weekday      string `json:"weekday"`
	Sections     string `json:"sections"`
	StartSection int    `json:"startSection"`
	EndSection   int    `json:"endSection"`
	Week         string `json:"week"`
	Weeks        []int  `json:"weeks"`
	LessonHours  string `json:"lessonHours"`
	Credits      string `json:"credits"`
	Type         string `json:"type"`
}

// TableDTO 对应 POST /api/func/graduate/table 的 data。
type TableDTO struct {
	Info            TableInfoDTO `json:"info"`
	LessonsTable    []LessonDTO  `json:"lessonsTable"`
	PracticeLessons []any        `json:"practiceLessons"`
}

// ScoreDTO 为对外标准化的研究生成绩项。
type ScoreDTO struct {
	ID              string   `json:"id"`
	TermID          string   `json:"termId"`
	TermName        string   `json:"termName"`
	CourseCode      string   `json:"courseCode"`
	CourseName      string   `json:"courseName"`
	CourseType      string   `json:"courseType"`
	Credits         *float64 `json:"credits"`
	Score           string   `json:"score"`
	EquivalentScore *float64 `json:"equivalentScore"`
	ScoreType       string   `json:"scoreType"`
	GradePoint      *float64 `json:"gradePoint"`
	Passed          *bool    `json:"passed"`
	ExamType        string   `json:"examType"`
	Remark          string   `json:"remark"`
}

// ScoreListDTO 对应 POST /api/func/graduate/score 的 data。
type ScoreListDTO struct {
	Total  int        `json:"total"`
	Scores []ScoreDTO `json:"scores"`
}

// ExamDTO 为对外标准化的研究生考试项（兼容 spec §3.6 并透传 campus/examPlaces/examNumber）。
type ExamDTO struct {
	ID         string   `json:"id"`
	CourseName string   `json:"courseName"`
	ClassName  string   `json:"className"`
	ExamMode   string   `json:"examMode"`
	ExamTime   string   `json:"examTime"`
	StartTime  string   `json:"startTime"`
	EndTime    string   `json:"endTime"`
	ExamPlace  string   `json:"examPlace"`
	ExamPlaces []string `json:"examPlaces"`
	Campus     string   `json:"campus"`
	ExamNumber string   `json:"examNumber"`
}

// ExamListDTO 对应 POST /api/func/graduate/exam 的 data。
type ExamListDTO struct {
	TermID string    `json:"termId"`
	Exams  []ExamDTO `json:"exams"`
}

// ConvertTableDTO 将上游 Funnel 课表数据转换为对外标准 DTO。
func ConvertTableDTO(raw *FunnelTableData) *TableDTO {
	dto := &TableDTO{
		LessonsTable:    make([]LessonDTO, 0),
		PracticeLessons: make([]any, 0),
	}
	if raw == nil {
		return dto
	}
	dto.Info = TableInfoDTO{
		Name:      raw.Info.Name,
		ClassName: raw.Info.ClassName,
	}
	dto.LessonsTable = make([]LessonDTO, 0, len(raw.LessonsTable))
	for _, item := range raw.LessonsTable {
		startSec, endSec := ParseSections(item.Sections)
		dto.LessonsTable = append(dto.LessonsTable, LessonDTO{
			ID:           item.LessonID,
			LessonName:   item.LessonName,
			ClassName:    item.ClassName,
			ClassID:      "",
			TeacherName:  item.TeacherName,
			Campus:       item.Campus,
			LessonPlace:  item.LessonPlace,
			PlaceID:      "",
			Weekday:      item.Weekday,
			Sections:     item.Sections,
			StartSection: startSec,
			EndSection:   endSec,
			Week:         item.Week,
			Weeks:        ParseWeeks(item.Week),
			LessonHours:  item.LessonHours,
			Credits:      item.Credits,
			Type:         item.TeachingMethod,
		})
	}
	return dto
}

// ConvertScoreListDTO 将上游 Funnel 成绩列表转换为对外标准 DTO。
func ConvertScoreListDTO(items []FunnelScoreItem) *ScoreListDTO {
	scores := make([]ScoreDTO, 0, len(items))
	for _, item := range items {
		var eqScore *float64
		if strings.TrimSpace(item.ScoreType) == "百分制" {
			if val, err := strconv.ParseFloat(strings.TrimSpace(item.Score), 64); err == nil && !math.IsNaN(val) && !math.IsInf(val, 0) {
				v := val
				eqScore = &v
			}
		}
		scores = append(scores, ScoreDTO{
			ID:              item.ID,
			TermID:          item.TermID,
			TermName:        TermNameFromID(item.TermID),
			CourseCode:      item.CourseCode,
			CourseName:      item.CourseName,
			CourseType:      item.CourseType,
			Credits:         cloneFloat64Ptr(item.Credits),
			Score:           item.Score,
			EquivalentScore: eqScore,
			ScoreType:       item.ScoreType,
			GradePoint:      cloneFloat64Ptr(item.GradePoint),
			Passed:          cloneBoolPtr(item.Passed),
			ExamType:        item.ExamType,
			Remark:          "",
		})
	}
	return &ScoreListDTO{
		Total:  len(scores),
		Scores: scores,
	}
}

// ConvertExamListDTO 将上游 Funnel 考试列表转换为对外标准 DTO。
func ConvertExamListDTO(termID string, items []FunnelExamItem) *ExamListDTO {
	exams := make([]ExamDTO, 0, len(items))
	for _, item := range items {
		places := make([]string, 0, len(item.ExamPlaces))
		for _, p := range item.ExamPlaces {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				places = append(places, trimmed)
			}
		}
		examPlace := strings.Join(places, ", ")
		if examPlace == "" {
			examPlace = strings.TrimSpace(item.ExamPlace)
		}
		startTime, endTime := ParseExamTime(item.ExamTime)
		exams = append(exams, ExamDTO{
			ID:         item.LessonID,
			CourseName: item.LessonName,
			ClassName:  "",
			ExamMode:   item.ExamType,
			ExamTime:   item.ExamTime,
			StartTime:  startTime,
			EndTime:    endTime,
			ExamPlace:  examPlace,
			ExamPlaces: places,
			Campus:     item.Campus,
			ExamNumber: item.ExamNumber,
		})
	}
	return &ExamListDTO{
		TermID: termID,
		Exams:  exams,
	}
}

// ParseSections 解析节次字符串（如 "3-5" 或 "6"）为起止节次。
func ParseSections(sections string) (int, int) {
	s := strings.TrimSpace(sections)
	if s == "" {
		return 0, 0
	}
	parts := strings.Split(s, "-")
	switch len(parts) {
	case 1:
		v, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil || v <= 0 {
			return 0, 0
		}
		return v, v
	case 2:
		start, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		end, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err1 != nil || err2 != nil || start <= 0 || end < start {
			return 0, 0
		}
		return start, end
	default:
		return 0, 0
	}
}

var weekSegmentReplacer = strings.NewReplacer(
	"第", "",
	"周", "",
	"(单)", "",
	"（单）", "",
	"(双)", "",
	"（双）", "",
	"单", "",
	"双", "",
	" ", "",
)

// ParseWeeks 解析周次字符串（支持 "1-9,11-16周"、单双周、中文分隔符），返回升序去重切片（非 nil）。
func ParseWeeks(weekStr string) []int {
	s := strings.TrimSpace(weekStr)
	if s == "" {
		return []int{}
	}
	s = strings.NewReplacer("，", ",", "、", ",").Replace(s)
	segments := strings.Split(s, ",")

	seen := make(map[int]struct{})
	for _, rawSeg := range segments {
		seg := strings.TrimSpace(rawSeg)
		if seg == "" {
			continue
		}
		oddOnly := strings.Contains(seg, "单")
		evenOnly := strings.Contains(seg, "双")
		cleaned := weekSegmentReplacer.Replace(seg)
		if cleaned == "" {
			continue
		}
		bounds := strings.Split(cleaned, "-")
		var start, end int
		var err error
		switch len(bounds) {
		case 1:
			start, err = strconv.Atoi(bounds[0])
			if err != nil || start <= 0 || start > 52 {
				continue
			}
			end = start
		case 2:
			start, err = strconv.Atoi(bounds[0])
			if err != nil || start <= 0 {
				continue
			}
			end, err = strconv.Atoi(bounds[1])
			if err != nil || end < start || end > 52 {
				continue
			}
		default:
			continue
		}
		for w := start; w <= end; w++ {
			if oddOnly && w%2 == 0 {
				continue
			}
			if evenOnly && w%2 != 0 {
				continue
			}
			seen[w] = struct{}{}
		}
	}

	weeks := make([]int, 0, len(seen))
	for w := range seen {
		weeks = append(weeks, w)
	}
	sort.Ints(weeks)
	return weeks
}

var examTimePattern = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})[\s(]+(\d{2}:\d{2})(?::(\d{2}))?\s*-\s*(\d{2}:\d{2})(?::(\d{2}))?\)?$`)

// ParseExamTime 解析考试时间字符串（如 "2025-12-20 13:30-15:30"）为标准起止时间（"YYYY-MM-DD HH:mm:ss"）。
func ParseExamTime(examTime string) (string, string) {
	m := examTimePattern.FindStringSubmatch(strings.TrimSpace(examTime))
	if len(m) != 6 {
		return "", ""
	}
	date, startHM, startSec, endHM, endSec := m[1], m[2], m[3], m[4], m[5]
	if startSec == "" {
		startSec = "00"
	}
	if endSec == "" {
		endSec = "00"
	}
	return date + " " + startHM + ":" + startSec, date + " " + endHM + ":" + endSec
}

func cloneFloat64Ptr(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneBoolPtr(p *bool) *bool {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
