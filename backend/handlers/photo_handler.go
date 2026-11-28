package handlers

import (
	"math"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wira/photo-gallery/backend/config"
	"github.com/wira/photo-gallery/backend/middleware"
	"github.com/wira/photo-gallery/backend/models"
	"github.com/wira/photo-gallery/backend/services"
)

func UploadPhoto(c *gin.Context) {
	// 1. Ambil file dari request
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Image file is required",
		})
		return
	}
	defer file.Close()

	// 2. Validasi ukuran file (maksimal 5 MB)
	if header.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Image size must not exceed 5 MB",
		})
		return
	}

	// 3. Validasi ekstensi file
	ext := strings.ToLower(filepath.Ext(header.Filename))

	allowedExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}

	if !allowedExtensions[ext] {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Only JPG, JPEG, PNG, and WEBP are allowed",
		})
		return
	}

	// 4. Ambil metadata dari request
	title := strings.TrimSpace(c.PostForm("title"))
	description := c.PostForm("description")

	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Title is required",
		})
		return
	}

	// 5. Upload image ke ImageKit
	imageResult, err := services.UploadImage(file, header)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to upload image",
			"error":   err.Error(),
		})
		return
	}

	// 6. Simpan metadata ke PostgreSQL
	photo := models.Photo{
		UserID:      middleware.GetUserID(c),
		Title:       title,
		Description: description,
		ImageURL:    imageResult.URL,
		FileID:      imageResult.FileID,
	}

	result := config.DB.Create(&photo)
	if result.Error != nil {
		// Jika database gagal, hapus file yang sudah terupload
		_ = services.DeleteImage(imageResult.FileID)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to save photo",
		})
		return
	}

	// 7. Return response
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Photo uploaded successfully",
		"data":    photo,
	})
}

func GetAllPhotos(c *gin.Context) {
	var photos []models.Photo

	// 1. Ambil query parameter
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := strings.TrimSpace(c.Query("q"))

	// 2. Validasi pagination
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	// 3. Buat query database
	query := config.DB.
		Model(&models.Photo{}).
		Where("user_id = ?", middleware.GetUserID(c))

	// 4. Filter berdasarkan tanggal mulai
	startDate := c.Query("start_date")

	if startDate != "" {
		parsedDate, err := time.Parse("2006-01-02", startDate)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid start_date format. Use YYYY-MM-DD",
			})
			return
		}

		query = query.Where("created_at >= ?", parsedDate)
	}

	// 5. Filter berdasarkan tanggal akhir
	endDate := c.Query("end_date")

	if endDate != "" {
		parsedDate, err := time.Parse("2006-01-02", endDate)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid end_date format. Use YYYY-MM-DD",
			})
			return
		}

		nextDay := parsedDate.AddDate(0, 0, 1)

		query = query.Where("created_at < ?", nextDay)
	}

	// 6. Terapkan search
	if search != "" {
		keyword := "%" + search + "%"

		query = query.Where(
			"title ILIKE ? OR description ILIKE ?",
			keyword,
			keyword,
		)
	}

	// 7. Hitung total data
	var total int64

	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to count photos",
		})
		return
	}

	// 8. Validasi sorting
	sort := c.DefaultQuery("sort", "latest")

	order := "created_at DESC"

	switch sort {
	case "latest":
		order = "created_at DESC"
	case "oldest":
		order = "created_at ASC"
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid sort value. Use latest or oldest",
		})
		return
	}

	// 9. Ambil data dengan pagination dan sorting
	result := query.
		Order(order).
		Offset(offset).
		Limit(limit).
		Find(&photos)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve photos",
		})
		return
	}

	// 10. Hitung total halaman
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	// 11. Response
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Photos retrieved successfully",
		"data":    photos,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total_data":   total,
			"total_pages":  totalPages,
		},
	})
}

func GetPhotoByID(c *gin.Context) {
	var photo models.Photo

	// 1. Ambil ID user dari JWT Middleware
	userID := middleware.GetUserID(c)

	// 2. Ambil foto berdasarkan ID dan pemiliknya
	result := config.DB.
		Where("id = ? AND user_id = ?", c.Param("id"), userID).
		First(&photo)

	// 3. Periksa apakah foto ditemukan
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Photo not found",
		})
		return
	}

	// 4. Return response
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Photo retrieved successfully",
		"data":    photo,
	})
}

func UpdatePhoto(c *gin.Context) {
	var photo models.Photo

	// 1. Ambil user ID dari JWT Middleware
	userID := middleware.GetUserID(c)

	// 2. Cari foto berdasarkan ID dan pemiliknya
	result := config.DB.
		Where("id = ? AND user_id = ?", c.Param("id"), userID).
		First(&photo)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Photo not found",
		})
		return
	}

	// 3. Ambil data dari request
	var input struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request body",
		})
		return
	}

	// 4. Validasi input
	if input.Title == nil && input.Description == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "At least one field must be provided",
		})
		return
	}

	if input.Title != nil {
		*input.Title = strings.TrimSpace(*input.Title)

		if *input.Title == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Title cannot be empty",
			})
			return
		}
	}

	// 5. Siapkan data yang akan diperbarui
	updates := map[string]interface{}{}

	if input.Title != nil {
		updates["title"] = *input.Title
	}

	if input.Description != nil {
		updates["description"] = *input.Description
	}

	// 6. Update database
	result = config.DB.Model(&photo).Updates(updates)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update photo",
		})
		return
	}

	// 7. Ambil data terbaru
	config.DB.First(&photo, photo.ID)

	// 8. Return response
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Photo updated successfully",
		"data":    photo,
	})
}

func DeletePhoto(c *gin.Context) {
	var photo models.Photo

	// 1. Ambil user ID dari JWT Middleware
	userID := middleware.GetUserID(c)

	// 2. Cari foto berdasarkan ID dan pemiliknya
	result := config.DB.
		Where("id = ? AND user_id = ?", c.Param("id"), userID).
		First(&photo)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Photo not found",
		})
		return
	}

	// 3. Hapus gambar dari ImageKit
	err := services.DeleteImage(photo.FileID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to delete image from ImageKit",
			"error":   err.Error(),
		})
		return
	}

	// 4. Hapus metadata dari PostgreSQL
	result = config.DB.Delete(&photo)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Image deleted, but failed to delete photo data",
		})
		return
	}

	// 5. Return response
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Photo deleted successfully",
	})
}

func ReplacePhotoImage(c *gin.Context) {
	var photo models.Photo

	// 1. Ambil user ID dari JWT Middleware
	userID := middleware.GetUserID(c)

	// 2. Cari foto berdasarkan ID dan pemiliknya
	result := config.DB.
		Where("id = ? AND user_id = ?", c.Param("id"), userID).
		First(&photo)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Photo not found",
		})
		return
	}

	// 3. Ambil file gambar baru
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Image file is required",
		})
		return
	}
	defer file.Close()

	// 4. Validasi ukuran file (maksimal 5 MB)
	if header.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Image size must not exceed 5 MB",
		})
		return
	}

	// 5. Validasi ekstensi file
	ext := strings.ToLower(filepath.Ext(header.Filename))

	allowedExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}

	if !allowedExtensions[ext] {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Only JPG, JPEG, PNG, and WEBP are allowed",
		})
		return
	}

	// 6. Upload gambar baru ke ImageKit
	imageResult, err := services.UploadImage(file, header)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to upload new image",
		})
		return
	}

	// 7. Simpan informasi gambar lama
	oldFileID := photo.FileID

	// 8. Update data gambar di PostgreSQL
	result = config.DB.Model(&photo).Updates(map[string]interface{}{
		"image_url": imageResult.URL,
		"file_id":   imageResult.FileID,
	})

	if result.Error != nil {
		// Jika database gagal, hapus gambar baru dari ImageKit
		_ = services.DeleteImage(imageResult.FileID)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update photo",
		})
		return
	}

	// 9. Hapus gambar lama dari ImageKit
	err = services.DeleteImage(oldFileID)

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Photo updated, but failed to delete old image",
			"data": gin.H{
				"id":        photo.ID,
				"image_url": imageResult.URL,
			},
		})
		return
	}

	// 10. Return response
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Photo image replaced successfully",
		"data": gin.H{
			"id":        photo.ID,
			"image_url": imageResult.URL,
			"file_id":   imageResult.FileID,
		},
	})
}
