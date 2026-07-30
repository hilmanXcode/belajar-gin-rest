package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"go-rest-api/config"
	"go-rest-api/helpers"
	"go-rest-api/models"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type UserController struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewUserController(db *gorm.DB, redis *redis.Client) *UserController {
	return &UserController{
		db:    db,
		redis: redis,
	}
}

func (controller *UserController) User(ctx *gin.Context) {
	user, exists := ctx.Get("current_user")

	if !exists {
		ctx.JSON(
			http.StatusUnauthorized,
			helpers.APIResponse(
				http.StatusUnauthorized,
				false,
				"Unauthorized",
				nil,
			),
		)
		return
	}

	currentUser, ok := user.(models.User)

	if !ok {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(
				http.StatusInternalServerError,
				false,
				"Gagal membaca data user",
				nil,
			),
		)
		return
	}

	var detailUser models.User

	if err := controller.db.Preload("Profile").Preload("Posts").Preload("Hobbies").First(&detailUser, currentUser.Id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(
				http.StatusInternalServerError,
				helpers.APIResponse(
					http.StatusInternalServerError,
					false,
					"User tidak ditemukan",
					nil,
				),
			)
			return
		}

		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(
				http.StatusInternalServerError,
				false,
				"Gagal mengambil data user",
				nil,
			),
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		helpers.APIResponse(
			http.StatusOK,
			true,
			"Berhasil menampilkan data user",
			detailUser,
		),
	)

}

func (controller *UserController) GetAllUser(ctx *gin.Context) {

	// key redis

	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "10")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	cacheKey := fmt.Sprintf("users:page=%d:limit=%d", page, limit)

	// ambil data dari redis
	cache, err := controller.redis.Get(ctx, cacheKey).Result()

	if err == nil && cache != "" {
		var cachedResponse map[string]any

		if err := json.Unmarshal([]byte(cache), &cachedResponse); err == nil {
			ctx.JSON(
				http.StatusOK,
				helpers.APIResponse(
					http.StatusOK,
					true,
					"Berhasil menampilkan data dari redis",
					cachedResponse,
				),
			)
			return
		}

	}

	var users []models.User

	// ambil total data
	var total int64
	controller.db.Model(&models.User{}).Count(&total)

	//  ambil data sesuai page & limit
	if err := controller.db.Preload("Profile").Preload("Hobbies").Preload("Posts").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(
				http.StatusInternalServerError,
				false,
				"Gagal menampilkan semua data user",
				nil,
			),
		)

		return
	}

	pagination := gin.H{
		"total_data":         total,
		"total_data_in_page": len(users),
		"per_page":           limit,
		"current_page":       page,
		"last_page":          int(math.Ceil(float64(total) / float64(limit))),
	}

	response := gin.H{
		"pagination": pagination,
		"list":       users,
	}

	if offset >= int(total) {

		ctx.JSON(
			http.StatusOK,
			helpers.APIResponse(
				http.StatusOK,
				true,
				"Tidak ada data di halaman ini",
				response,
			),
		)

		return
	}

	bytes, _ := json.Marshal(response)

	controller.redis.Set(ctx, cacheKey, bytes, time.Minute)

	ctx.JSON(
		http.StatusOK,
		helpers.APIResponse(
			http.StatusOK,
			true,
			"Berhasil menampilkan semua data user",
			response,
		),
	)

}

func (controller *UserController) UpdateUser(ctx *gin.Context) {

	var updateUser struct {
		Name string `json:"name" validate:"required,min=3,max=200"`
	}

	// cek apakah request body berupa json
	if err := ctx.ShouldBindJSON(&updateUser); err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			helpers.APIResponse(http.StatusBadRequest, false, "JSON Request tidak valid", nil),
		)

		return
	}

	// validasi request/data yang di kirim oleh user
	if err := helpers.GetValidator().Struct(updateUser); err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			helpers.APIResponse(http.StatusBadRequest, false, "Validasi gagal", helpers.ParseValidationErrors(err)),
		)

		return
	}

	userToken, exists := ctx.Get("current_user")

	if !exists {
		ctx.JSON(
			http.StatusUnauthorized,
			helpers.APIResponse(
				http.StatusUnauthorized,
				false,
				"Unauthorized",
				nil,
			),
		)
		return
	}

	user := userToken.(models.User)

	user.Name = updateUser.Name

	if err := controller.db.Save(&user).Error; err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(
				http.StatusInternalServerError,
				false,
				"Gagal mengupdate data user",
				nil,
			),
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		helpers.APIResponse(
			http.StatusOK,
			true,
			"Berhasil mengupdate data",
			user,
		),
	)

}

func (controller *UserController) DeleteUser(ctx *gin.Context) {

	id := ctx.Param("id")

	// cari user berdasarkan user id
	var user models.User
	if err := controller.db.First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			ctx.JSON(
				http.StatusNotFound,
				helpers.APIResponse(
					http.StatusNotFound,
					false,
					"Data user tidak ditemukan",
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

		return
	}

	// hapus dengan soft delete
	if err := controller.db.Delete(&user).Error; err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(
				http.StatusInternalServerError,
				false,
				"Gagal menghapus user",
				nil,
			),
		)

		return
	}

	if err := config.InvalidateRedisCache(controller.redis, ctx, "users:*"); err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(
				http.StatusInternalServerError,
				false,
				"Gagal menghapus data di redis",
				nil,
			),
		)

		return
	}

	ctx.JSON(
		http.StatusOK,
		helpers.APIResponse(
			http.StatusOK,
			true, "Berhasil menghapus data user",
			nil,
		),
	)

}

func (controller *UserController) GetUserPosts(ctx *gin.Context) {
	userId := ctx.Param("id")
	var user models.User

	if err := controller.db.First(&user, userId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(
				http.StatusInternalServerError,
				helpers.APIResponse(
					http.StatusInternalServerError,
					false,
					"User tidak ditemukan",
					nil,
				),
			)
			return
		}

		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(
				http.StatusInternalServerError,
				false,
				"Gagal mengambil data user",
				nil,
			),
		)
		return
	}

	var posts []models.Post

	if err := controller.db.Where("user_id = ?", user.Id).Find(&posts).Error; err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			helpers.APIResponse(
				http.StatusInternalServerError,
				false,
				"Gagal mengambil postingan user",
				nil,
			),
		)
	}

	ctx.JSON(
		http.StatusOK,
		helpers.APIResponse(
			http.StatusOK,
			true,
			"Berhasil menampilkan data postingan",
			gin.H{
				"user_id": user.Id,
				"posts":   posts,
			},
		),
	)
}
