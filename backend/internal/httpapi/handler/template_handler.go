package handler

import (
	"net/http"

	"github.com/akshay/obe-backend/internal/domain"
	"github.com/gin-gonic/gin"
)

// ListTemplates returns all templates.
func (h *Handlers) ListTemplates(c *gin.Context) {
	ts, err := h.Templates.List(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, ts)
}

// GetTemplate returns one template.
func (h *Handlers) GetTemplate(c *gin.Context) {
	id, ok := paramUint(c, "id")
	if !ok {
		return
	}
	t, err := h.Templates.Get(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

// CreateTemplate stores a new template (admin only).
func (h *Handlers) CreateTemplate(c *gin.Context) {
	var t domain.Template
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.Templates.Create(c.Request.Context(), &t); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, t)
}

// UpdateTemplate edits a template (admin only).
func (h *Handlers) UpdateTemplate(c *gin.Context) {
	id, ok := paramUint(c, "id")
	if !ok {
		return
	}
	var in domain.Template
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t, err := h.Templates.Update(c.Request.Context(), id, &in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

// DeleteTemplate removes a template (admin only).
func (h *Handlers) DeleteTemplate(c *gin.Context) {
	id, ok := paramUint(c, "id")
	if !ok {
		return
	}
	if err := h.Templates.Delete(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Template deleted successfully"})
}
