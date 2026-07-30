package controllers

import (
	"errors"
	"go-rest-api/helpers"
	"go-rest-api/middleware"
	"go-rest-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthController struct {
	db *gorm.DB
}

func NewAuthController(db *gorm.DB) *AuthController {
	return &AuthController{
		db: db,
	}
}

func (controller *AuthController) Register(ctx *gin.Context) {

	var register struct {
		Name            string `json:"name" validate:"required,min=3,max=200"`
		Email           string `json:"email" validate:"required,email"`
		Password        string `json:"password" validate:"required,min=6"`
		ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
	}

	// cek apakah request body berupa json
	if err := ctx.ShouldBindJSON(&register); err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			helpers.APIResponse(http.StatusBadRequest, false, "JSON Request tidak valid", nil),
		)

		return
	}

	if err := helpers.GetValidator().Struct(register); err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			helpers.APIResponse(http.StatusBadRequest, false, "Validasi gagal", helpers.ParseValidationErrors(err)),
		)

		return
	}

	// cek apakah email sudah terdaftar
	var existingUser models.User
	result := controller.db.Where("email = ?", register.Email).First(&existingUser)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(http.StatusInternalServerError, false, "Gagal memeriksa email", nil),
		)
		return
	}

	if result.RowsAffected > 0 {
		ctx.JSON(
			http.StatusBadRequest,
			helpers.APIResponse(http.StatusBadRequest, false, "Email sudah terdaftar", nil),
		)
		return
	}

	// hash password
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(register.Password), bcrypt.DefaultCost)

	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(http.StatusInternalServerError, false, "Gagal enkripsi password", nil),
		)
		return
	}

	// masukkan ke dalam struct
	user := models.User{
		Name:     register.Name,
		Email:    register.Email,
		Password: string(hashPassword),
	}

	// insert ke database
	if err := controller.db.Create(&user).Error; err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(http.StatusInternalServerError, false, "Gagal menambahkan user", nil),
		)
		return
	}

	// response berhasil
	ctx.JSON(
		http.StatusCreated,
		helpers.APIResponse(http.StatusCreated, true, "Berhasil menambahkan user", user),
	)

}

func (controller *AuthController) Login(ctx *gin.Context) {
	var login struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=6"`
	}

	// cek apakah request body berupa json
	if err := ctx.ShouldBindJSON(&login); err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			helpers.APIResponse(http.StatusBadRequest, false, "JSON Request tidak valid", nil),
		)

		return
	}

	if err := helpers.GetValidator().Struct(login); err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			helpers.APIResponse(http.StatusBadRequest, false, "Validasi gagal", helpers.ParseValidationErrors(err)),
		)

		return
	}

	// cari berdasarkan email
	var user models.User
	err := controller.db.Preload("Profile").Where("email = ?", login.Email).First(&user).Error

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(http.StatusInternalServerError, false, "Gagal memeriksa email", nil),
		)
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		ctx.JSON(
			http.StatusUnauthorized,
			helpers.APIResponse(http.StatusUnauthorized, false, "Email tidak ditemukan", nil),
		)
		return
	}

	// cocokkan password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(login.Password)); err != nil {
		ctx.JSON(
			http.StatusUnauthorized,
			helpers.APIResponse(http.StatusUnauthorized, false, "Password tidak sesuai", nil),
		)
		return
	}

	// generate token
	token, err := middleware.GenerateJWT(int(user.Id))

	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(http.StatusInternalServerError, false, "Gagal generate token", nil),
		)
		return
	}

	// berhasil login
	ctx.JSON(
		http.StatusOK,
		helpers.APIResponse(http.StatusOK, true, "Login berhasil", gin.H{
			"user":  user,
			"token": token,
		}),
	)

}
