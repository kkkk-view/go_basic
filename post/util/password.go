package util

import (
	"log"

	"golang.org/x/crypto/bcrypt"
)

// 根据密码生成摘要。密码长度不能超过72字节
func GenPass(pwd []byte) []byte {
	digest, err := bcrypt.GenerateFromPassword(pwd, bcrypt.DefaultCost)
	if err != nil {
		log.Println(err)
	}
	return digest
}

// 检查密码和摘要是否吻合
func CheckPass(pwd, digest []byte) bool {
	err := bcrypt.CompareHashAndPassword(digest, pwd)
	return err == nil
}
