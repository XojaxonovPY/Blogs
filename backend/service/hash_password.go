package service

import (
	"log/slog"
	"runtime"

	"github.com/alexedwards/argon2id"
)

var customParams = &argon2id.Params{
	Memory:      32 * 1024, // 32 MB RAM (1-2 GB RAM'li serverlar uchun ideal)
	Iterations:  2,         // 32 MB xotira bilan OWASP kamida 2 ta iteratsiya tavsiya qiladi
	Parallelism: uint8(runtime.NumCPU()),
	SaltLength:  16,
	KeyLength:   32,
}

func GeneratePassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, customParams)
	if err != nil {
		slog.Error(err.Error())
	}
	return hash, err
}

func CheckPassword(originalPassword, hashPassword string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(originalPassword, hashPassword)
	if err != nil {
		slog.Error(err.Error())
	}
	return match, err
}
