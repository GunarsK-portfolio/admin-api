package handlers

import (
	"net/http"
	"strconv"

	commonHandlers "github.com/GunarsK-portfolio/portfolio-common/handlers"

	"github.com/GunarsK-portfolio/admin-api/internal/models"
	"github.com/gin-gonic/gin"
)

// GetAllCertifications godoc
// @Summary Get all certifications
// @Description Get all certification entries
// @Tags Portfolio - Certifications
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Certification
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /portfolio/certifications [get]
func (h *Handler) GetAllCertifications(c *gin.Context) {
	certs, err := h.repo.GetAllCertifications(c.Request.Context())
	if err != nil {
		commonHandlers.LogAndRespondError(c, http.StatusInternalServerError, err, "failed to fetch certifications")
		return
	}

	c.JSON(http.StatusOK, certs)
}

// GetCertificationByID godoc
// @Summary Get certification by ID
// @Description Get a single certification entry by ID
// @Tags Portfolio - Certifications
// @Produce json
// @Security BearerAuth
// @Param id path int true "Certification ID"
// @Success 200 {object} models.Certification
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /portfolio/certifications/{id} [get]
func (h *Handler) GetCertificationByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		commonHandlers.RespondError(c, http.StatusBadRequest, "invalid id")
		return
	}

	cert, err := h.repo.GetCertificationByID(c.Request.Context(), id)
	if err != nil {
		commonHandlers.HandleRepositoryError(c, err, "certification not found", "failed to fetch certification")
		return
	}

	c.JSON(http.StatusOK, cert)
}

// CreateCertification godoc
// @Summary Create certification
// @Description Create a new certification entry
// @Tags Portfolio - Certifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param certification body models.Certification true "Certification data"
// @Success 201 {object} models.Certification
// @Header 201 {string} Location "URL of the created resource"
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /portfolio/certifications [post]
func (h *Handler) CreateCertification(c *gin.Context) {
	var cert models.Certification
	if err := c.ShouldBindJSON(&cert); err != nil {
		commonHandlers.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.repo.CreateCertification(c.Request.Context(), &cert); err != nil {
		commonHandlers.HandleRepositoryError(c, err, "", "failed to create certification")
		return
	}

	setLocationHeader(c, cert.ID)
	c.JSON(http.StatusCreated, cert)
}

// UpdateCertification godoc
// @Summary Update certification
// @Description Update an existing certification entry
// @Tags Portfolio - Certifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Certification ID"
// @Param certification body models.Certification true "Certification data"
// @Success 200 {object} models.Certification
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /portfolio/certifications/{id} [put]
func (h *Handler) UpdateCertification(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		commonHandlers.RespondError(c, http.StatusBadRequest, "invalid id")
		return
	}

	var cert models.Certification
	if err := c.ShouldBindJSON(&cert); err != nil {
		commonHandlers.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	cert.ID = id
	if err := h.repo.UpdateCertification(c.Request.Context(), &cert); err != nil {
		commonHandlers.HandleRepositoryError(c, err, "certification not found", "failed to update certification")
		return
	}

	c.JSON(http.StatusOK, cert)
}

// DeleteCertification godoc
// @Summary Delete certification
// @Description Delete a certification entry
// @Tags Portfolio - Certifications
// @Security BearerAuth
// @Param id path int true "Certification ID"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /portfolio/certifications/{id} [delete]
func (h *Handler) DeleteCertification(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		commonHandlers.RespondError(c, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.repo.DeleteCertification(c.Request.Context(), id); err != nil {
		commonHandlers.HandleRepositoryError(c, err, "certification not found", "failed to delete certification")
		return
	}

	c.Status(http.StatusNoContent)
}
