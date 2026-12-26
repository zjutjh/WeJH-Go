package models

import "time"

type User struct {
	ID              int    // 登录编号
	Username        string // 登录编号
	Type            UserType
	StudentID       string // 学号
	JHPassword      string // 密码
	WechatOpenID    string // 小程序 openID
	UnionID         string
	LibPassword     string // 图书馆密码
	ZFPassword      string // 正方教务系统密码
	DeviceID        string // 生成的设备 uuid
	PhoneNum        string // 易校园绑定的手机号
	YxyUid          string // 易校园uid
	OauthPassword   string // 统一身份认证密码
	OauthAccount    string `gorm:"type:varchar(64);index;comment:'统一身份认证账号'"`
	EducationLevel  string `gorm:"type:varchar(16);comment:'培养层次'"`
	CreateTime      time.Time
	ThemePreference string `gorm:"type:varchar(10);default:'auto';comment:'主题偏好'" json:"theme_preference"` // 用户主题偏好 (light:浅色, dark:深色, auto:自动)默认设置为 auto
}

// EffectiveOauthAccount 返回有效的统一身份认证账号，OauthAccount 为空时回退到 StudentID。
func (u *User) EffectiveOauthAccount() string {
	if u == nil {
		return ""
	}
	if u.OauthAccount != "" {
		return u.OauthAccount
	}
	return u.StudentID
}

type UserType int

const (
	Undergraduate        UserType = 0
	Postgraduate         UserType = 1
	ForU                 UserType = 2
	Admin                UserType = 3
	StudentAffairsCenter UserType = 4
)
