package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ExportPDF streams a (role-protected) question paper or answer key PDF.
func (h *Handlers) ExportPDF(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	id, ok := paramUint(c, "paper_id")
	if !ok {
		return
	}
	answerKey := c.Query("mode") == "answer_key"
	out, err := h.Export.ExportPDF(c.Request.Context(), id, user, answerKey)
	if err != nil {
		fail(c, err)
		return
	}
	stream(c, out.ContentType, out.Filename, out.Data)
}

// ExportExcel streams the paper's question bank as an xlsx file.
func (h *Handlers) ExportExcel(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	id, ok := paramUint(c, "paper_id")
	if !ok {
		return
	}
	out, err := h.Export.ExportExcel(c.Request.Context(), id, user)
	if err != nil {
		fail(c, err)
		return
	}
	stream(c, out.ContentType, out.Filename, out.Data)
}

func stream(c *gin.Context, contentType, filename string, data []byte) {
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Data(http.StatusOK, contentType, data)
}
