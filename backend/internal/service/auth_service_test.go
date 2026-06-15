package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantOK   bool
	}{
		// 有效密码
		{"valid: 8chars letters+digit", "abcd1234", true},
		{"valid: long with special", "MyP@ssword123!", true},
		{"valid: minimum 8 with letters+digit", "a1b2c3d4", true},
		{"valid: uppercase and digit", "ABCDEFGH1", true},

		// 无效密码
		{"too short", "abc1", false},
		{"only letters", "abcdefgh", false},
		{"only digits", "12345678", false},
		{"exactly 7 chars", "abc1234", false},
		{"chinese characters no letter", "密码123456", false},
		{"empty", "", false},
		{"7 letters 1 digit (8 total)", "abcdefg1", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantOK, validatePassword(tt.password))
		})
	}
}

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name     string
		username string
		wantOK   bool
	}{
		// 有效用户名
		{"valid: 4chars lowercase", "abcd", true},
		{"valid: with digits and underscore", "user_001", true},
		{"valid: max 32 chars", "abcdefghij1234567890_ABCDEFGHIJ", true},
		{"valid: uppercase OK", "UserName123", true},

		// 无效用户名
		{"too short: 3chars", "abc", false},
		{"contains special char", "user@name", false},
		{"contains hyphen", "user-name", false},
		{"contains chinese", "用户1234", false},
		{"too long: 33chars", "abcdefghij1234567890_ABCDEFGHIJKL", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantOK, validateUsername(tt.username))
		})
	}
}
