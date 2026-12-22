package utils

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

func GetUserID(ctx *gin.Context) (uuid.UUID, error) {
	userID, err := uuid.Parse(ctx.GetString("user_id"))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user_id in context: %v", err)
	}
	return userID, nil
}

// BearerToken strips the "Bearer " prefix from an Authorization header value.
func BearerToken(header string) string {
	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}

// AccessClaims is what an access token carries about its user.
type AccessClaims struct {
	UserID string
	// Type is the users.type column at login time, e.g. "system_admin".
	Type string
}

// ParseAccessToken validates an HS256 access token and returns its user_id.
func ParseAccessToken(secret, tokenString string) (string, error) {
	claims, err := ParseAccessClaims(secret, tokenString)
	if err != nil {
		return "", err
	}
	return claims.UserID, nil
}

// ParseAccessClaims validates an HS256 access token and returns its claims.
func ParseAccessClaims(secret, tokenString string) (AccessClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return AccessClaims{}, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return AccessClaims{}, errors.New("invalid token")
	}

	// refresh tokens are opaque, but reject anything explicitly typed otherwise
	if typ, ok := claims["typ"].(string); ok && typ != "access" {
		return AccessClaims{}, errors.New("not an access token")
	}
	userID, ok := claims["user_id"].(string)
	if !ok || userID == "" {
		return AccessClaims{}, errors.New("token has no user_id")
	}
	userType, _ := claims["user_type"].(string)
	return AccessClaims{UserID: userID, Type: userType}, nil
}
