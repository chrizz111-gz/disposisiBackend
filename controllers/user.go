package controllers

import (
	"net/http"

	"github.com/fiorelln/disposisi/config"
	"github.com/fiorelln/disposisi/models"
	"github.com/gin-gonic/gin"
)

func ListUsers(c *gin.Context) {
	var users []models.User

	if err := config.DB.
		Preload("Jabatans.Jabatan").
		Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data user"})
		return
	}

	result := []gin.H{}
	for _, u := range users {
		jabatans := []string{}
		for _, uj := range u.Jabatans {
			jabatans = append(jabatans, uj.Jabatan.NamaJabatan)
		}
		result = append(result, gin.H{
			"id":       u.ID,
			"name":     u.Name,
			"email":    u.Email,
			"jabatans": jabatans,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan"})
		return
	}

	config.DB.Where("id_user = ?", id).Delete(&models.UserJabatan{})

	if err := config.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User berhasil dihapus"})
}

func ListJabatan(c *gin.Context) {
	type JabatanResult struct {
		IDJabatan   uint   `json:"id_jabatan"`
		NamaJabatan string `json:"nama_jabatan"`
		PunyaUser   bool   `json:"punya_user"`
	}

	var jabatans []models.Jabatan
	if err := config.DB.Find(&jabatans).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data jabatan"})
		return
	}

	result := []JabatanResult{}
	for _, j := range jabatans {
		var count int64
		config.DB.Model(&models.UserJabatan{}).Where("id_jabatan = ?", j.ID).Count(&count)
		result = append(result, JabatanResult{
			IDJabatan:   j.ID,
			NamaJabatan: j.NamaJabatan,
			PunyaUser:   count > 0,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}
