package middleware

import (
	"go-rest-api/helpers"
	"go-rest-api/models"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

func GenerateJWT(userId int) (string, error) {

	secretKey := []byte(viper.GetString("jwt.secret-key"))

	claims := jwt.MapClaims{
		"user_id": userId,
		"exp":     time.Now().Add(time.Hour).Unix(), // token akan expired dalam 1 jam
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(secretKey)
}

func AuthMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// cek apakah endpoint menggunakan Authorization
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.JSON(
				http.StatusUnauthorized,
				helpers.APIResponse(http.StatusUnauthorized, false, "Authorization tidak ditemukan", nil),
			)

			ctx.Abort()
			return
		}

		// split "Bearer token"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			ctx.JSON(
				http.StatusUnauthorized,
				helpers.APIResponse(http.StatusUnauthorized, false, "Authorization harus menggunakan Bearer", nil),
			)

			ctx.Abort()
			return
		}

		tokenString := parts[1]
		secretKey := []byte(viper.GetString("jwt.secret-key"))
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenMalformed
			}
			return secretKey, nil
		})

		if err != nil || !token.Valid {
			ctx.JSON(
				http.StatusUnauthorized,
				helpers.APIResponse(http.StatusUnauthorized, false, "Token tidak valid atau kadaluarsa", nil),
			)

			ctx.Abort()
			return
		}

		// cek apakah token sesuai dengan claims
		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			ctx.JSON(
				http.StatusUnauthorized,
				helpers.APIResponse(
					http.StatusUnauthorized,
					false,
					"Token tidak sesuai aturan",
					nil,
				),
			)

			ctx.Abort()

			return
		}

		userId, ok := claims["user_id"]

		if !ok {
			ctx.JSON(
				http.StatusUnauthorized,
				helpers.APIResponse(
					http.StatusUnauthorized,
					false,
					"Token dari user tidak valid",
					nil,
				),
			)

			ctx.Abort()
			return
		}

		// cari user berdasarkan user id
		var user models.User
		if err := db.First(&user, userId).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				ctx.JSON(
					http.StatusUnauthorized,
					helpers.APIResponse(
						http.StatusUnauthorized,
						false,
						"User tidak ditemukan",
						nil,
					),
				)
			} else {
				ctx.JSON(
					http.StatusInternalServerError,
					helpers.APIResponse(
						http.StatusInternalServerError,
						false,
						"Gagal menemukan user",
						nil,
					),
				)
			}
			ctx.Abort()
			return
		}

		ctx.Set("current_user", user)
		ctx.Next()
	}
}
