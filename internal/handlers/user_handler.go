package handlers

import (
	"errors"
	"gorm-trial/internal/auth"
	"gorm-trial/internal/models"
	"gorm-trial/internal/repo"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserHandler struct {
	UserRepo  *repo.UserRepo
	JwtSecret string
}

func GetUserHandler(repo *repo.UserRepo, secret string) *UserHandler {
	return &UserHandler{UserRepo: repo, JwtSecret: secret}

}

type RegisterUserInput struct {
	UserName string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUserInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRes struct {
	Token string `json:"token"`
	User  *models.User
}

func (h *UserHandler) Register(c *gin.Context) {

	var input RegisterUserInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json format",
		})
		return
	}

	if len(input.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "password must be greater than 6 characters",
		})
		return
	}

	res, err := h.UserRepo.InsertUser(c, input.Email, input.UserName, input.Password)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, res)

}

func (h *UserHandler) Login(c *gin.Context) {
	var input LoginUserInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{

				"error": "Invalid json format",
			})
		return
	}

	if len(input.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "password must be greater than 6 characters",
		})
		return
	}

	res, err := h.UserRepo.GetUserByEmail(c, input.Email)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "email not registered",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(res.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid password",
		})
		return
	}

	token, err := auth.NewToken(h.JwtSecret, res)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "something went wrong",
		})

	}

	var send LoginRes = LoginRes{
		Token: token,
		User:  res,
	}

	c.JSON(http.StatusAccepted, send)

}
