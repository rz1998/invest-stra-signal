/*
 * @Author: rz1998 rz1998@126.com
 * @Date: 2023-08-03 12:38:12
 * @LastEditors: error: error: git config user.name & please set dead value or install git && error: git config user.email & please set dead value or install git & please set dead value or install git
 * @LastEditTime: 2024-10-31 10:47:32
 * @FilePath: /github.com/rz1998/invest/stra/signal/util.go
 * @Description:
 *
 */
package signal

import (
	"fmt"

	"github.com/dgrijalva/jwt-go"
	"github.com/rz1998/invest-stra-signal/types/signalStra"
)

// FromSignal2CSV 信号转换为csv
func FromSignal2CSV(signals []*signalStra.SSignalStra) string {
	var contents string
	// 生成标题行
	signal := &signalStra.SSignalStra{}
	contents = signal.Title() + "\n"
	// 生成内容行
	if len(signals) > 0 {
		for _, signal := range signals {
			contents += fmt.Sprintf("%s\n", signal)
		}
	}
	return contents
}

// GenerateToken 生成Token值
func GenerateToken(mapClaims jwt.MapClaims, key string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, mapClaims)
	return token.SignedString([]byte(key))
}

// ParseToken token: "eyJhbGciO...解析token"
func ParseToken(token string, secret string) (*jwt.MapClaims, error) {
	claim, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims := claim.Claims.(jwt.MapClaims)
	return &claims, nil
}
