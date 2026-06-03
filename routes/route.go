package routes

import (
	"github.com/fiorelln/disposisi/controllers"
	"github.com/fiorelln/disposisi/helpers"
	"github.com/fiorelln/disposisi/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/seed-admin", controllers.SeedAdmin)

	r.GET("/genhash", func(c *gin.Context) {
		hash, _ := helpers.HashPassword("test123")
		c.JSON(200, gin.H{"hash": hash})
	})

	AuthRoutes(r)
	AdminRoutes(r)
	SuratMasukRoutes(r)
	SuratKeluarRoutes(r)
	DisposisiRoutes(r)
	DashboardRoutes(r)
	DocsRoutes(r)
	JabatanRoutes(r) // ← pindah ke sini
}

func AuthRoutes(r *gin.Engine) {
	auth := r.Group("/auth")
	auth.POST("/login", controllers.Login)
	auth.POST("/forgot-password", controllers.ForgotPassword)
	auth.POST("/verify-otp", controllers.VerifyOTP)
	auth.POST("/reset-password", controllers.ResetPassword)
}

func AdminRoutes(r *gin.Engine) {
	admin := r.Group("/admin")
	admin.Use(middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin"))
	admin.POST("/users", controllers.Register)
	admin.GET("/users", controllers.ListUsers)
	admin.DELETE("/users/:id", controllers.DeleteUser)
}

func SuratMasukRoutes(r *gin.Engine) {
	sm := r.Group("/surat-masuk")
	sm.Use(middlewares.AuthMiddleware())

	sm.POST("/upload", middlewares.RoleMiddleware("admin"), controllers.UploadSuratMasuk)
	sm.GET("/:surat_id", controllers.GetSuratMasuk)
	sm.GET("", controllers.ListSuratMasuk)
}

func SuratKeluarRoutes(r *gin.Engine) {
	sk := r.Group("/surat-keluar")
	sk.Use(middlewares.AuthMiddleware())

	sk.POST("/upload", middlewares.RoleMiddleware("admin"), controllers.UploadSuratKeluar)
	sk.GET("/:surat_id", controllers.GetSuratKeluar)
	sk.GET("", controllers.ListSuratKeluar)
	sk.POST("/approve", middlewares.RoleMiddleware("kepala sekolah"), controllers.ApproveSuratKeluar)
	sk.POST("/selesai/:surat_id", middlewares.RoleMiddleware("admin"), controllers.TuSelesaikanSuratKeluar) // ← tambah di sini
}
func DisposisiRoutes(r *gin.Engine) {
	disposisi := r.Group("/disposisi")
	disposisi.Use(middlewares.AuthMiddleware())

	disposisi.POST("", middlewares.RoleMiddleware("admin"), controllers.CreateDisposisi)
	disposisi.POST("/approve", middlewares.RoleMiddleware("kepala sekolah"), controllers.ApproveDisposisi)
	disposisi.POST("/teruskan-user", middlewares.RoleMiddleware("admin"), controllers.TuTeruskanKeUser)
	disposisi.POST("/baca", controllers.BacaDisposisi) // ← tambah ini
	disposisi.GET("/surat/:surat_id", controllers.GetDisposisi)
	disposisi.GET("", controllers.ListDisposisi)
}

// Tambah group baru di bawahnya:
func JabatanRoutes(r *gin.Engine) {
	r.GET("/jabatan", middlewares.AuthMiddleware(), controllers.ListJabatan)
}

func DashboardRoutes(r *gin.Engine) {
	dashboard := r.Group("/dashboard")
	dashboard.Use(middlewares.AuthMiddleware())
	dashboard.GET("", controllers.Dashboard)
}

func DocsRoutes(r *gin.Engine) {
	r.GET("/docs", func(c *gin.Context) {
		c.File("docs/index.html")
	})
	r.GET("/openapi.yaml", func(c *gin.Context) {
		c.File("openapi.yaml")
	})
}
