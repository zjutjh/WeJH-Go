package userServices

import (
	"strconv"
	"time"
	"wejh-go/app/apiException"
	"wejh-go/app/models"
	"wejh-go/app/services/funnelServices"
	"wejh-go/config/api/funnelApi"
	"wejh-go/config/database"
)

func SetZFPassword(user *models.User, password, api string) error {
	user.ZFPassword = password
	_, err := funnelServices.BindPassword(user, strconv.Itoa(time.Now().Year()), "3", api, funnelApi.ZF)
	if err != nil {
		return err
	}
	encrypted := encryptUserField(password, user.JHPassword)
	return database.DB.Model(user).Select("ZFPassword").Updates(&models.User{ZFPassword: encrypted}).Error
}

func SetOauthPassword(user *models.User, password, api string) error {
	user.OauthPassword = password
	_, err := funnelServices.BindPassword(user, strconv.Itoa(time.Now().Year()), "3", api, funnelApi.Oauth)
	if err != nil {
		return err
	}
	encrypted := encryptUserField(password, user.JHPassword)
	return database.DB.Model(user).Select("OauthPassword").Updates(&models.User{OauthPassword: encrypted}).Error
}

func SetPhoneNum(user *models.User, phoneNum string) {
	user.PhoneNum = phoneNum
	encrypted := encryptUserField(phoneNum, user.JHPassword)
	database.DB.Model(user).Select("PhoneNum").Updates(&models.User{PhoneNum: encrypted})
}

func SetYxyUid(user *models.User, yxyUid string) {
	user.YxyUid = yxyUid
	database.DB.Model(user).Select("YxyUid").Updates(&models.User{YxyUid: yxyUid})
}

func SetDeviceID(user *models.User, deviceID string) {
	user.DeviceID = deviceID
	database.DB.Model(user).Select("DeviceID").Updates(&models.User{DeviceID: deviceID})
}

func DelPassword(err error, user *models.User, passwordType string) {
	if err == apiException.NoThatPasswordOrWrong || err == apiException.OAuthNotUpdate {
		switch passwordType {
		case "ZF":
			user.ZFPassword = ""
			database.DB.Model(user).Select("ZFPassword").Updates(&models.User{ZFPassword: ""})
		case "OAUTH":
			user.OauthPassword = ""
			database.DB.Model(user).Select("OauthPassword").Updates(&models.User{OauthPassword: ""})
		case "Library":
			user.LibPassword = ""
			database.DB.Model(user).Select("LibPassword").Updates(&models.User{LibPassword: ""})
		}
	}
}
