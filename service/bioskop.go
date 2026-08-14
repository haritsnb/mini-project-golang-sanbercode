package service

import (
	"net/http"
	"strconv"

	"golang-gin/model"
	"golang-gin/repository"

	"github.com/gin-gonic/gin"
)

func CreateBioskop(ctx *gin.Context) {
	var input model.Bioskop
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Nama dan Lokasi wajib diisi!"})
		return
	}

	if err := repository.CreateBioskop(&input); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan data", "error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"status": "success", "message": "Berhasil menambahkan bioskop", "data": input})
}

func GetAllBioskop(ctx *gin.Context) {
	data, err := repository.GetAllBioskop()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data", "error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": "success", "data": data})
}

func GetBioskopByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format ID tidak valid!"})
		return
	}

	data, err := repository.GetBioskopByID(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data", "error": err.Error()})
		return
	}

	if data == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Bioskop tidak ditemukan!"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": "success", "data": data})
}

func UpdateBioskop(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format ID tidak valid!"})
		return
	}

	var input model.Bioskop
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Nama dan Lokasi wajib diisi!"})
		return
	}

	found, err := repository.UpdateBioskop(id, &input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memperbarui data", "error": err.Error()})
		return
	}

	if !found {
		ctx.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Bioskop tidak ditemukan, gagal memperbarui!"})
		return
	}

	input.ID = id
	ctx.JSON(http.StatusOK, gin.H{"status": "success", "message": "Berhasil memperbarui data bioskop", "data": input})
}

func DeleteBioskop(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format ID tidak valid!"})
		return
	}

	found, err := repository.DeleteBioskop(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus data", "error": err.Error()})
		return
	}

	if !found {
		ctx.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Bioskop tidak ditemukan, gagal menghapus!"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": "success", "message": "Berhasil menghapus data bioskop"})
}
