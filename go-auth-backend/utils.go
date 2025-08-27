package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt"
)

func GetUserInfo(accessToken string) (map[string]interface{}, error) {
	userInfoEndpoint := "https://www.googleapis.com/oauth2/v2/userinfo"
	url := fmt.Sprintf("%s?access_token=%s", userInfoEndpoint, accessToken)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var userInfo map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	return userInfo, nil
}

func SignJWT(userInfo map[string]interface{}) (string, error) {
	key := os.Getenv("SECRET_KEY")
	claims := jwt.MapClaims{
		"sub":   userInfo["id"],
		"name":  userInfo["name"],
		"email": userInfo["email"],
		"iss":   "oauth-app-golang",
		"exp":   time.Now().Add(time.Hour * 24 * 30).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(key))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
