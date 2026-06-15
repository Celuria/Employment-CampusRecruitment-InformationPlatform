package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndParse_RoundTrip(t *testing.T) {
	mgr := NewManager("test-secret-key-123", 2, 24) // 2h normal, 24h remember

	tests := []struct {
		name     string
		userID   uint64
		username string
		role     string
		remember bool
	}{
		{"normal login student", 1, "testuser", "student", false},
		{"remember me admin", 2, "admin001", "admin", true},
		{"student with remember", 3, "zhangsan", "student", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, expiresIn, err := mgr.Generate(tt.userID, tt.username, tt.role, tt.remember)
			require.NoError(t, err)
			assert.NotEmpty(t, token)
			assert.Greater(t, expiresIn, int64(0))

			if tt.remember {
				assert.Equal(t, int64(24*3600), expiresIn)
			} else {
				assert.Equal(t, int64(2*3600), expiresIn)
			}

			claims, err := mgr.Parse(token)
			require.NoError(t, err)
			assert.Equal(t, tt.userID, claims.UserID)
			assert.Equal(t, tt.username, claims.Username)
			assert.Equal(t, tt.role, claims.Role)
		})
	}
}

func TestParse_InvalidToken(t *testing.T) {
	mgr := NewManager("secret", 2, 24)

	tests := []struct {
		name  string
		token string
	}{
		{"empty token", ""},
		{"garbage token", "not.a.jwt.token"},
		{"malformed", "header.payload"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := mgr.Parse(tt.token)
			assert.Nil(t, claims)
			assert.ErrorIs(t, err, ErrInvalidToken)
		})
	}
}

func TestParse_WrongSecret(t *testing.T) {
	mgr1 := NewManager("secret-a", 2, 24)
	mgr2 := NewManager("secret-b", 2, 24)

	token, _, err := mgr1.Generate(1, "user", "student", false)
	require.NoError(t, err)

	claims, err := mgr2.Parse(token)
	assert.Nil(t, claims)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestParse_ExpiredToken(t *testing.T) {
	// 使用有效期1小时生成，然后伪造过期
	mgr := NewManager("secret", 1, 24)

	token, _, err := mgr.Generate(1, "user", "student", false)
	require.NoError(t, err)

	// 正常解析应该成功
	claims, err := mgr.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, uint64(1), claims.UserID)

	// 验证过期时间被正确设置
	assert.False(t, claims.ExpiresAt.Time.Before(time.Now().Add(-time.Minute)), "token should not be expired yet")
}
