package handlers

import (
	"gorm-trial/internal/middleware"
	"gorm-trial/internal/repo"
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"
)

type NotesHandler struct {
	NotesRepo *repo.NotesRepo
}

func GetNoteHanlerS(notesRepo *repo.NotesRepo) *NotesHandler {
	return &NotesHandler{NotesRepo: notesRepo}
}

type NoteInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (h *NotesHandler) Add(c *gin.Context) {
	var note NoteInput

	if err := c.ShouldBindJSON(&note); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": "invalid json format",
		})
		return
	}

	userId, ok := middleware.GetUserID(c)

	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": "authetication error",
		})
		return
	}

	res, err := h.NotesRepo.Create(c, note.Title, note.Description, userId)

	if err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, res)

}

func (h *NotesHandler) GetAll(c *gin.Context) {
	userId, ok := middleware.GetUserID(c)

	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": "authetication error",
		})
		return
	}

	res, err := h.NotesRepo.GetAll(c, userId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, res)

}

func (h *NotesHandler) Update(c *gin.Context) {
	idStr := c.Param("id")

	noteId, err := uuid.Parse(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid url request",
		})
		return
	}

	var input NoteInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": "invalid json format",
		})
		return
	}

	userId, ok := middleware.GetUserID(c)

	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": "authetication error",
		})
		return
	}

	u_userId, err := uuid.Parse(userId)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": "authetication error",
		})
		return
	}

	err = h.NotesRepo.Update(c, input.Title, input.Description, noteId, u_userId)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "successful update",
	})

}

func (h *NotesHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")

	noteId, err := uuid.Parse(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid url request",
		})
		return
	}

	userId, ok := middleware.GetUserID(c)

	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": "authetication error",
		})
		return
	}

	u_userId, err := uuid.Parse(userId)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": "authetication error",
		})
		return
	}

	err = h.NotesRepo.Delete(c, u_userId, noteId)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "Item was deleted successfully!",
	})

}
