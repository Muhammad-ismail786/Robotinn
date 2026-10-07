package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/application"
	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/domain"
)

type ProfileHandler struct {
	profileService *application.ProfileService
}

func NewProfileHandler(
	profileService *application.ProfileService,
) *ProfileHandler {
	return &ProfileHandler{
		profileService: profileService,
	}
}

type profileRequest struct {
	FirstName    *string `json:"first_name"`
	LastName     *string `json:"last_name"`
	Phone        *string `json:"phone"`
	DateOfBirth  *string `json:"date_of_birth"`
	Gender       *string `json:"gender"`
	ProfileImage *string `json:"profile_image"`
	Address      *string `json:"address"`
	Bio          *string `json:"bio"`
}

type profileResponse struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	FirstName    *string   `json:"first_name"`
	LastName     *string   `json:"last_name"`
	Phone        *string   `json:"phone"`
	DateOfBirth  *string   `json:"date_of_birth"`
	Gender       *string   `json:"gender"`
	ProfileImage *string   `json:"profile_image"`
	Address      *string   `json:"address"`
	Bio          *string   `json:"bio"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (h *ProfileHandler) CreateProfile(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	var req profileRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	var dateOfBirth *time.Time

	if req.DateOfBirth != nil && *req.DateOfBirth != "" {
		parsedDate, err := time.Parse("2006-01-02", *req.DateOfBirth)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "date_of_birth must be in YYYY-MM-DD format",
			})
			return
		}

		dateOfBirth = &parsedDate
	}

	profile, err := h.profileService.CreateProfile(
		c.Request.Context(),
		userID,
		req.FirstName,
		req.LastName,
		req.Phone,
		dateOfBirth,
		req.Gender,
		req.ProfileImage,
		req.Address,
		req.Bio,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, toProfileResponse(profile))
}

func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	profile, err := h.profileService.GetProfile(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, toProfileResponse(profile))
}

func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	var req profileRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	var dateOfBirth *time.Time

	if req.DateOfBirth != nil && *req.DateOfBirth != "" {
		parsedDate, err := time.Parse("2006-01-02", *req.DateOfBirth)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "date_of_birth must be in YYYY-MM-DD format",
			})
			return
		}

		dateOfBirth = &parsedDate
	}

	profile, err := h.profileService.UpdateProfile(
		c.Request.Context(),
		userID,
		req.FirstName,
		req.LastName,
		req.Phone,
		dateOfBirth,
		req.Gender,
		req.ProfileImage,
		req.Address,
		req.Bio,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, toProfileResponse(profile))
}

func getUserID(c *gin.Context) (uuid.UUID, error) {
	value, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, errors.New("user id not found")
	}

	userIDString, ok := value.(string)
	if !ok {
		return uuid.Nil, errors.New("invalid user id type")
	}

	return uuid.Parse(userIDString)
}

func toProfileResponse(profile domain.Profile) profileResponse {
	var dateOfBirth *string

	if profile.DateOfBirth != nil {
		value := profile.DateOfBirth.Format("2006-01-02")
		dateOfBirth = &value
	}

	return profileResponse{
		ID:           profile.ID,
		UserID:       profile.UserID,
		FirstName:    profile.FirstName,
		LastName:     profile.LastName,
		Phone:        profile.Phone,
		DateOfBirth:  dateOfBirth,
		Gender:       profile.Gender,
		ProfileImage: profile.ProfileImage,
		Address:      profile.Address,
		Bio:          profile.Bio,
		CreatedAt:    profile.CreatedAt,
		UpdatedAt:    profile.UpdatedAt,
	}
}
