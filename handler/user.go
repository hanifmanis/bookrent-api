package handler

import (
	"bookrent-api/middleware"
	"bookrent-api/model"
	"bookrent-api/usecase"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type AuthHandler struct {
	authUsecase usecase.AuthUsecase
}

func NewAuthHandler(authUsecase usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{authUsecase: authUsecase}
}

func writeUserResponse(c *gin.Context, httpStatus int, code string, desc string, data any) {
	c.JSON(httpStatus, model.Response{
		ResponseCode: code,
		ResponseDesc: desc,
		ResponseData: data,
	})
}

func writeUsecaseError(c *gin.Context, err error) {
	var appErr *usecase.AppError
	if errors.As(err, &appErr) {
		code := "01"
		if appErr.Code >= http.StatusInternalServerError {
			code = "500"
		}
		writeUserResponse(c, appErr.Code, code, appErr.Message, nil)
		return
	}
	writeUserResponse(c, http.StatusInternalServerError, "500", "internal server error", nil)
}

// RegisterCustomer godoc
// @Summary Register customer baru
// @Description Mendaftarkan akun customer baru untuk mengakses bookrent API
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.AuthInputRegister true "Payload registrasi user"
// @Success 201 {object} model.Response{response_data=model.UserRegisterResponse}
// @Failure 400 {object} model.Response
// @Failure 409 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /users/register [post]
func (h *AuthHandler) RegisterUser(c *gin.Context) {
	reqID := c.GetString("request_id")
	var input model.AuthInputRegister

	if err := c.ShouldBindJSON(&input); err != nil {
		logrus.WithFields(logrus.Fields{
			"req_id": reqID,
		}).WithError(err).Warn("invalid register request body")

		writeUserResponse(c, http.StatusBadRequest, "400", "input request tidak valid: "+err.Error(), nil)
		return
	}

	if err := input.Validate(); err != nil {
		logrus.WithFields(logrus.Fields{
			"req_id": reqID,
		}).WithError(err).Warn("invalid register request")

		writeUserResponse(c, http.StatusBadRequest, "400", "input request tidak valid: "+err.Error(), nil)
		return
	}

	res, err := h.authUsecase.Register(input)
	if err != nil {
		var appErr *usecase.AppError
		if errors.As(err, &appErr) {
			logrus.WithFields(logrus.Fields{
				"req_id": reqID,
				"name":   input.Name,
				"email":  input.Email,
			}).WithError(err).Warn("failed to register user")

			writeUserResponse(c, appErr.Code, "01", appErr.Message, nil)
			return
		}

		logrus.WithFields(logrus.Fields{
			"req_id": reqID,
		}).WithError(err).Error("unexpected error on register")
		writeUserResponse(c, http.StatusInternalServerError, "500", "terjadi kesalahan server", nil)
		return
	}

	logrus.WithFields(logrus.Fields{
		"req_id": reqID,
		"id":     res.ID,
		"email":  res.Email,
		"name":   res.Name,
	}).Info("customer created successfully")

	writeUserResponse(c, http.StatusCreated, "00", "berhasil register", res)
}

// LoginUser godoc
// @Summary Login user
// @Description Autentikasi user menggunakan email dan password serta mengembalikan JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body model.AuthInputLogin true "Payload login user"
// @Success 200 {object} model.Response{response_data=model.LoginResponse}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /users/login [post]
func (h *AuthHandler) LoginUser(c *gin.Context) {
	reqID := c.GetString("request_id")
	var input model.AuthInputLogin

	if err := c.ShouldBindJSON(&input); err != nil {
		logrus.WithFields(logrus.Fields{
			"req_id": reqID,
		}).WithError(err).Warn("invalid login request body")

		writeUserResponse(c, http.StatusBadRequest, "400", "input request tidak valid: "+err.Error(), nil)
		return
	}

	if err := input.Validate(); err != nil {
		logrus.WithFields(logrus.Fields{
			"req_id": reqID,
		}).WithError(err).Warn("invalid login request")

		writeUserResponse(c, http.StatusBadRequest, "400", "input request tidak valid: "+err.Error(), nil)
		return
	}

	res, err := h.authUsecase.Login(input)
	if err != nil {
		var appErr *usecase.AppError
		if errors.As(err, &appErr) {
			logrus.WithFields(logrus.Fields{
				"req_id": reqID,
				"email":  input.Email,
			}).WithError(err).Warn("failed to login user")

			writeUserResponse(c, appErr.Code, "01", appErr.Message, nil)
			return
		}

		logrus.WithFields(logrus.Fields{
			"req_id": reqID,
		}).WithError(err).Error("unexpected error on login")

		writeUserResponse(c, http.StatusInternalServerError, "500", "terjadi kesalahan server", nil)
		return
	}

	logrus.WithFields(logrus.Fields{
		"req_id": reqID,
		"email":  res.Data.Email,
	}).Info("user login successfully")

	writeUserResponse(c, http.StatusOK, "00", "login berhasil", res)
}

// GetCustomerByID godoc
// @Summary Ambil profil customer
// @Description Mengambil profil customer yang sedang login
// @Tags Customer
// @Security BearerAuth
// @Produce json
// @Success 200 {object} model.Response{response_data=model.Customer}
// @Failure 401 {object} model.Response
// @Failure 404 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /customers/profile [get]
func (h *AuthHandler) GetCustomerByID(c *gin.Context) {
	reqID := c.GetString("request_id")

	Id, ok := middleware.CurrentUserID(c)
	if !ok {
		logrus.WithFields(logrus.Fields{
			"req_id": reqID,
		}).Warn("invalid token")

		writeUserResponse(c, http.StatusUnauthorized, "401", "tidak terautentikasi", nil)
		return
	}

	res, err := h.authUsecase.GetCustomerProfile(Id)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"req_id":      reqID,
			"customer.id": Id,
		}).WithError(err).Warn("failed to get user profile")

		writeUsecaseError(c, err)
		return
	}

	logrus.WithFields(logrus.Fields{
		"req_id":      reqID,
		"customer_id": Id,
	}).Info("get user detail success")

	writeUserResponse(c, http.StatusOK, "00", "berhasil mengambil profil customer", res)
}

// CreateWorkout godoc
// @Summary Top up saldo
// @Description Membuat data workout baru milik user yang sedang login
// @Tags Customer
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.DepositTransactionsRequest true "Payload workout baru"
// @Success 201 {object} model.Response{response_data=model.DepositTransactions}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /customers/topup [post]
func (h *AuthHandler) TopUpDeposit(c *gin.Context) {
	reqID := c.GetString("request_id")

	customerID, ok := middleware.CurrentCustomerID(c)
	if !ok {
		logrus.WithFields(logrus.Fields{
			"req_id": reqID,
		}).Warn("invalid token")

		writeUserResponse(c, http.StatusUnauthorized, "401", "tidak terautentikasi", nil)
		return
	}

	var req model.DepositTransactionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.WithFields(logrus.Fields{
			"req_id":      reqID,
			"customer_id": customerID,
		}).WithError(err).Warn("invalid create workout request")

		writeUserResponse(c, http.StatusBadRequest, "400", "input request tidak valid: "+err.Error(), nil)
		return
	}

	if err := req.Validate(); err != nil {
		logrus.WithFields(logrus.Fields{
			"req_id":  reqID,
			"user_id": customerID,
		}).WithError(err).Warn("invalid create workout request")

		writeUserResponse(c, http.StatusBadRequest, "400", "input request tidak valid: "+err.Error(), nil)
		return
	}

	deposit, err := h.authUsecase.TopUpDeposit(customerID, req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"req_id":  reqID,
			"user_id": customerID,
		}).WithError(err).Warn("failed to create workout")

		writeUsecaseError(c, err)
		return
	}

	logrus.WithFields(logrus.Fields{
		"req_id":  reqID,
		"user_id": customerID,
	}).Info("create workout success")

	writeUserResponse(c, http.StatusCreated, "00", "berhasil tambah saldo", deposit)
}

// GetWorkouts godoc
// @Summary Ambil daftar buku
// @Description Mengambil seluruh workout milik user yang sedang login
// @Tags books
// @Produce json
// @Success 200 {object} model.Response{response_data=[]model.Book}
// @Failure 401 {object} model.Response
// @Failure 500 {object} model.Response
// @Router /books [get]
func (h *AuthHandler) GetBook(c *gin.Context) {
	reqID := c.GetString("request_id")

	books, err := h.authUsecase.GetBook()
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"req_id": reqID,
		}).WithError(err).Warn("failed to get books")

		writeUsecaseError(c, err)
		return
	}

	logrus.WithFields(logrus.Fields{
		"req_id": reqID,
		"count":  len(books),
	}).Info("get workouts success")

	writeUserResponse(c, http.StatusOK, "00", "berhasil mengambil daftar buku", books)
}
