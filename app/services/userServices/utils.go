package userServices

import (
	"strings"
	"wejh-go/app/config"
	"wejh-go/app/models"
	"wejh-go/app/utils"
)

func stripSalt(decrypted, salt string) string {
	if decrypted == "" {
		return ""
	}
	if salt == "" {
		return decrypted
	}
	if !strings.HasSuffix(decrypted, salt) {
		return ""
	}
	return strings.TrimSuffix(decrypted, salt)
}

func DecryptUserKeyInfo(user *models.User) {
	key := config.GetEncryptKey()
	if user.ZFPassword != "" {
		slt := utils.AesDecrypt(user.ZFPassword, key)
		user.ZFPassword = stripSalt(slt, user.JHPassword)
	}
	if user.LibPassword != "" {
		slt := utils.AesDecrypt(user.LibPassword, key)
		user.LibPassword = stripSalt(slt, user.JHPassword)
	}
	if user.PhoneNum != "" {
		slt := utils.AesDecrypt(user.PhoneNum, key)
		user.PhoneNum = stripSalt(slt, user.JHPassword)
	}
	if user.OauthPassword != "" {
		slt := utils.AesDecrypt(user.OauthPassword, key)
		user.OauthPassword = stripSalt(slt, user.JHPassword)
	}
}

func encryptUserField(plain, salt string) string {
	if plain == "" {
		return ""
	}
	return utils.AesEncrypt(plain+salt, config.GetEncryptKey())
}

func EncryptUserKeyInfo(user *models.User) {
	key := config.GetEncryptKey()
	if user.ZFPassword != "" {
		user.ZFPassword = utils.AesEncrypt(user.ZFPassword+user.JHPassword, key) //salt
	}
	if user.LibPassword != "" {
		user.LibPassword = utils.AesEncrypt(user.LibPassword+user.JHPassword, key)
	}
	if user.PhoneNum != "" {
		user.PhoneNum = utils.AesEncrypt(user.PhoneNum+user.JHPassword, key)
	}
	if user.OauthPassword != "" {
		user.OauthPassword = utils.AesEncrypt(user.OauthPassword+user.JHPassword, key)
	}
}
