package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/application"
	platformauth "github.com/muhammad-ismail786/robotinn/backend/internal/platform/auth"
)

type UserHandler struct {
	register       *application.RegisterUseCase
	login          *application.LoginUseCase
	refreshToken   *application.RefreshTokenUseCase
	logout         *application.LogoutUseCase
	jwtSecret      string
	forgotPassword *application.ForgotPasswordUseCase
	verifyResetOTP *application.VerifyResetOTPUseCase
	resetPassword  *application.ResetPasswordUseCase
}

func NewUserHandler(
	register *application.RegisterUseCase,
	login *application.LoginUseCase,
	refreshToken *application.RefreshTokenUseCase,
	logout *application.LogoutUseCase,
	jwtSecret string,
	forgotPassword *application.ForgotPasswordUseCase,
	verifyResetOTP *application.VerifyResetOTPUseCase,
	resetPassword *application.ResetPasswordUseCase,
) *UserHandler {
	return &UserHandler{
		register:       register,
		login:          login,
		refreshToken:   refreshToken,
		logout:         logout,
		jwtSecret:      jwtSecret,
		forgotPassword: forgotPassword,
		verifyResetOTP: verifyResetOTP,
		resetPassword:  resetPassword,
	}
}

type registerRequest struct {
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type verifyResetOTPRequest struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}
type resetPasswordRequest struct {
	Email       string `json:"email"`
	OTP         string `json:"otp"`
	NewPassword string `json:"new_password"`
}

func (h *UserHandler) Register(c *gin.Context) {
	var req registerRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	user, err := h.register.Execute(
		c.Request.Context(),
		req.Email,
		req.Phone,
		req.Password,
		req.FirstName,
		req.LastName,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":         user.ID,
		"email":      user.Email,
		"phone":      user.Phone,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
	})
}

func (h *UserHandler) Login(c *gin.Context) {
	var req loginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	user, err := h.login.Execute(
		c.Request.Context(),
		req.Email,
		req.Password,
	)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid email or password",
		})
		return
	}

	accessToken, err := platformauth.GenerateAccessToken(
		user.ID,
		h.jwtSecret,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to generate access token",
		})
		return
	}

	refreshToken, err := h.refreshToken.Create(
		c.Request.Context(),
		user.ID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to generate refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":            user.ID,
		"email":         user.Email,
		"phone":         user.Phone,
		"first_name":    user.FirstName,
		"last_name":     user.LastName,
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
	})
}

func (h *UserHandler) RefreshToken(c *gin.Context) {
	var req refreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if req.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "refresh_token is required",
		})
		return
	}

	accessToken, newRefreshToken, err :=
		h.refreshToken.Refresh(
			c.Request.Context(),
			req.RefreshToken,
			h.jwtSecret,
		)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid or expired refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessToken,
		"refresh_token": newRefreshToken,
		"token_type":    "Bearer",
	})
}

func (h *UserHandler) Logout(c *gin.Context) {
	var req refreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if req.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "refresh_token is required",
		})
		return
	}

	if err := h.logout.Execute(
		c.Request.Context(),
		req.RefreshToken,
	); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid or already revoked refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "logout successful",
	})
}

func (h *UserHandler) ForgotPassword(c *gin.Context) {
	var req forgotPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "email is required",
		})
		return
	}

	otp, err := h.forgotPassword.Execute(
		c.Request.Context(),
		req.Email,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to create password reset OTP",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "password reset OTP created successfully",
		"otp":     otp,
	})
}

func (h *UserHandler) VerifyResetOTP(c *gin.Context) {
	var req verifyResetOTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "email is required",
		})
		return
	}

	if req.OTP == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "otp is required",
		})
		return
	}

	if err := h.verifyResetOTP.Execute(
		c.Request.Context(),
		req.Email,
		req.OTP,
	); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "OTP verified successfully",
	})
}

func (h *UserHandler) ResetPassword(c *gin.Context) {
	var req resetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "email is required",
		})
		return
	}

	if req.OTP == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "otp is required",
		})
		return
	}

	if req.NewPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "new password is required",
		})
		return
	}

	if err := h.resetPassword.Execute(
		c.Request.Context(),
		req.Email,
		req.OTP,
		req.NewPassword,
	); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "password reset successful",
	})
}
