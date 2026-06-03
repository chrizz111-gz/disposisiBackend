package controllers

import (
	"net/http"
	"strings"
	"time"

	"github.com/fiorelln/disposisi/config"
	"github.com/fiorelln/disposisi/models"
	"github.com/gin-gonic/gin"
)

func getUserID(c *gin.Context) uint {
	userID, _ := c.Get("user_id")
	switch v := userID.(type) {
	case uint:
		return v
	case float64:
		return uint(v)
	default:
		return 0
	}
}

func getRole(c *gin.Context) string {
	role, _ := c.Get("role")
	if r, ok := role.(string); ok {
		return strings.ToLower(r)
	}
	return ""
}

// CreateDisposisi — TU kirim surat masuk ke Kepsek
func CreateDisposisi(c *gin.Context) {
	var input struct {
		IDSuratMasuk uint   `json:"id_surat_masuk" binding:"required"`
		IDKepsek     uint   `json:"id_kepsek" binding:"required"`
		Catatan      string `json:"catatan"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var surat models.SuratMasuk
	if err := config.DB.First(&surat, input.IDSuratMasuk).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Surat masuk tidak ditemukan"})
		return
	}

	disposisi := models.Disposisi{
		IDSuratMasuk:    &input.IDSuratMasuk,
		IDKepsek:        &input.IDKepsek,
		CatatanKepsek:   input.Catatan,
		StatusDisposisi: "belum_dibaca",
		StatusApproval:  "menunggu",
	}

	if err := config.DB.Create(&disposisi).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat disposisi"})
		return
	}

	// trigger DB sudah handle id_disposisi_aktif, tapi update status_alur manual
	config.DB.Model(&surat).Update("status_alur", "disposisi_kepsek")

	c.JSON(http.StatusOK, gin.H{
		"message":   "Disposisi berhasil dibuat",
		"disposisi": disposisi,
	})
}

// ApproveDisposisi — Kepsek approve/tolak + isi semua field
func ApproveDisposisi(c *gin.Context) {
	uid := getUserID(c)

	var input struct {
		DisposisiID          uint   `json:"disposisi_id" binding:"required"`
		IsApproved           bool   `json:"is_approved"`
		TanggapanSaran       string `json:"tanggapan_saran"`
		ProsesLanjut         string `json:"proses_lanjut"`
		KoordinasiKonfirmasi string `json:"koordinasi_konfirmasi"`
		CatatanKepsek        string `json:"catatan_kepsek"`
		IDJabatanPenerima    []uint `json:"id_jabatan_penerima"` // ← tanpa binding:"required"
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var disposisi models.Disposisi
	if err := config.DB.First(&disposisi, input.DisposisiID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Disposisi tidak ditemukan"})
		return
	}

	now := time.Now()
	disposisi.IDKepsek = &uid
	disposisi.ApprovalAt = &now
	disposisi.TanggapanSaran = input.TanggapanSaran
	disposisi.ProsesLanjut = input.ProsesLanjut
	disposisi.KoordinasiKonfirmasi = input.KoordinasiKonfirmasi
	disposisi.CatatanKepsek = input.CatatanKepsek

	if input.IsApproved {
		// Validasi jabatan wajib dipilih
		if len(input.IDJabatanPenerima) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Pilih minimal 1 jabatan penerima"})
			return
		}

		// Validasi semua jabatan punya user
		for _, idJabatan := range input.IDJabatanPenerima {
			var count int64
			config.DB.Model(&models.UserJabatan{}).Where("id_jabatan = ?", idJabatan).Count(&count)
			if count == 0 {
				var jabatan models.Jabatan
				config.DB.First(&jabatan, idJabatan)
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "Jabatan '" + jabatan.NamaJabatan + "' belum memiliki user",
				})
				return
			}
		}

		disposisi.StatusApproval = "disetujui"
		disposisi.StatusDisposisi = "sedang_dikerjakan"
		config.DB.Save(&disposisi)

		// Insert distribusi_sm untuk setiap jabatan
		for _, idJabatan := range input.IDJabatanPenerima {
			idJabatanCopy := idJabatan
			distribusi := models.DistribusiSM{
				IDDisposisi: input.DisposisiID,
				IDJabatan:   &idJabatanCopy,
				Status:      "belum_dibaca",
			}
			if err := config.DB.Create(&distribusi).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat distribusi"})
				return
			}
		}

	} else {
		disposisi.StatusApproval = "ditolak"
		disposisi.StatusDisposisi = "selesai"
		config.DB.Save(&disposisi)
	}

	if disposisi.IDSuratMasuk != nil {
		statusVerifikasi := "disetujui"
		if !input.IsApproved {
			statusVerifikasi = "ditolak"
		}
		config.DB.Model(&models.SuratMasuk{}).
			Where("id_surat_masuk = ?", *disposisi.IDSuratMasuk).
			Updates(map[string]interface{}{
				"status_verifikasi":  statusVerifikasi,
				"user_verifikasi":    uid,
				"tanggal_verifikasi": now,
			})
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Disposisi berhasil diproses",
		"disposisi": disposisi,
	})
}

// TuTeruskanKeUser — TU pilih jabatan penerima, sistem cari semua user dengan jabatan itu
func TuTeruskanKeUser(c *gin.Context) {
	var input struct {
		DisposisiID uint `json:"disposisi_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var disposisi models.Disposisi
	if err := config.DB.First(&disposisi, input.DisposisiID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Disposisi tidak ditemukan"})
		return
	}

	if disposisi.StatusApproval != "disetujui" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Disposisi belum disetujui Kepsek"})
		return
	}

	if disposisi.StatusDisposisi == "selesai" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Surat sudah pernah diteruskan"})
		return
	}

	config.DB.Model(&disposisi).Update("status_disposisi", "selesai")

	if disposisi.IDSuratMasuk != nil {
		config.DB.Model(&models.SuratMasuk{}).
			Where("id_surat_masuk = ?", *disposisi.IDSuratMasuk).
			Update("status_alur", "diteruskan")
	}

	c.JSON(http.StatusOK, gin.H{"message": "Surat berhasil diteruskan ke penerima"})
}

// GetDisposisi — detail disposisi by surat masuk
func GetDisposisi(c *gin.Context) {
	suratID := c.Param("surat_id")

	var disposisi models.Disposisi
	if err := config.DB.
		Preload("SuratMasuk").
		Preload("Kepsek").
		Preload("Penerima").
		Preload("Distribusi.Jabatan"). // ← tambah ini
		Where("id_surat_masuk = ?", suratID).
		First(&disposisi).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Disposisi tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": disposisi})
}

// ListDisposisi — role-aware
func ListDisposisi(c *gin.Context) {
	uid := getUserID(c)
	role := getRole(c)
	status := c.Query("status")

	var disposisis []models.Disposisi
	query := config.DB.
		Preload("SuratMasuk").
		Preload("Kepsek").
		Preload("Penerima").
		Preload("Distribusi.Jabatan")

	switch {
	case role == "admin" || role == "pegawai":
		if status != "" {
			query = query.Where("status_approval = ?", status)
		}

	case role == "kepala sekolah":
		query = query.Where("id_kepsek = ? AND status_approval = 'menunggu'", uid)

	default:
		// Cari jabatan user yang login
		var userJabatans []models.UserJabatan
		config.DB.Where("id_user = ?", uid).Find(&userJabatans)

		jabatanIDs := []uint{}
		for _, uj := range userJabatans {
			jabatanIDs = append(jabatanIDs, uj.JabatanID)
		}

		if len(jabatanIDs) == 0 {
			c.JSON(http.StatusOK, gin.H{"data": []models.Disposisi{}})
			return
		}

		// Cari disposisi_id dari distribusi_sm berdasarkan jabatan
		var distribusiIDs []uint
		config.DB.Model(&models.DistribusiSM{}).
			Where("id_jabatan IN ?", jabatanIDs).
			Pluck("id_disposisi", &distribusiIDs)

		if len(distribusiIDs) == 0 {
			c.JSON(http.StatusOK, gin.H{"data": []models.Disposisi{}})
			return
		}

		query = query.Where("id_disposisi IN ?", distribusiIDs)
	}

	if err := query.Order("tanggal_disposisi DESC").Find(&disposisis).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": disposisis})
}

// ApproveSuratKeluar — Kepsek approve/reject surat keluar
func ApproveSuratKeluar(c *gin.Context) {
	uid := getUserID(c)

	var input struct {
		SuratKeluarID uint   `json:"surat_keluar_id" binding:"required"`
		IsApproved    bool   `json:"is_approved"`
		Catatan       string `json:"catatan"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var surat models.SuratKeluar
	if err := config.DB.First(&surat, input.SuratKeluarID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Surat keluar tidak ditemukan"})
		return
	}

	now := time.Now()
	statusVerifikasi := "disetujui"
	statusAlur := "diteruskan"
	if !input.IsApproved {
		statusVerifikasi = "ditolak"
		statusAlur = "diterima_tu"
	}

	config.DB.Model(&surat).Updates(map[string]interface{}{
		"status_verifikasi":  statusVerifikasi,
		"user_verifikasi":    uid,
		"tanggal_verifikasi": now,
		"catatan_verifikasi": input.Catatan,
		"status_alur":        statusAlur,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "Surat keluar berhasil diproses",
		"status":  statusVerifikasi,
	})
}

// BacaDisposisi — User tandai surat sudah dibaca
func BacaDisposisi(c *gin.Context) {
	uid := getUserID(c)

	var input struct {
		DisposisiID uint `json:"disposisi_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Cari jabatan user yang login
	var userJabatans []models.UserJabatan
	config.DB.Where("id_user = ?", uid).Find(&userJabatans)

	jabatanIDs := []uint{}
	for _, uj := range userJabatans {
		jabatanIDs = append(jabatanIDs, uj.JabatanID)
	}

	if len(jabatanIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User tidak memiliki jabatan"})
		return
	}

	// Update status distribusi_sm → dibaca
	now := time.Now()
	result := config.DB.Model(&models.DistribusiSM{}).
		Where("id_disposisi = ? AND id_jabatan IN ? AND status = 'belum_dibaca'", input.DisposisiID, jabatanIDs).
		Updates(map[string]interface{}{
			"status":  "dibaca",
			"read_at": now,
		})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Surat berhasil ditandai sudah dibaca"})
}
