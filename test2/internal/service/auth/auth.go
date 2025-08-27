package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"test2/config"

	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

var token = "some-random-token"

type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *AuthService) Login(email string, password string) (string, error) {
	fmt.Print(email, password, "email")
	rdb := config.RedisConnection()
	defer rdb.Close()
	key := fmt.Sprintf("login_%s", email)
	user, err := rdb.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}

	var u User
	if err := json.Unmarshal([]byte(user), &u); err != nil {
		return "", errors.New("failed to parse user data")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	u.Password = ""
	return token, nil
}

func (s *AuthService) Register(realname, email, password string) error {
	rdb := config.RedisConnection()
	defer rdb.Close()

	key := fmt.Sprintf("login_%s", email)
	_, err := rdb.Get(ctx, key).Result()
	if err == nil {
		return errors.New("user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	u := User{
		Realname: realname,
		Email:    email,
		Password: string(hashedPassword),
	}

	data, err := json.Marshal(u)
	if err != nil {
		return err
	}

	if err := rdb.Set(ctx, key, data, 0).Err(); err != nil {
		return err
	}

	fmt.Print("User registered:", u.Email)
	return nil
}
