package usecase

import (
	"bookrent-api/model"
	"bookrent-api/repository"
	"bookrent-api/service"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

type AuthUsecase interface {
	Register(input model.AuthInputRegister) (model.UserRegisterResponse, error)
	Login(input model.AuthInputLogin) (model.LoginResponse, error)
	GetCustomerProfile(userID uint) (model.Customer, error)
	TopUpDeposit(customerID int, input model.DepositTransactionsRequest) (model.DepositTransactions, error)
	GetBook() ([]model.Book, error)
}

type authUsecase struct {
	userRepo repository.UserRepository
}

func NewAuthUsecase(userRepo repository.UserRepository) AuthUsecase {
	return &authUsecase{userRepo: userRepo}
}

func (u *authUsecase) Register(input model.AuthInputRegister) (model.UserRegisterResponse, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.UserRegisterResponse{}, &AppError{
			Code:    http.StatusInternalServerError,
			Message: "gagal enkripsi password",
			Err:     err,
		}
	}

	user := model.User{
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	customer := model.Customer{
		Name:    input.Name,
		Phone:   input.Phone,
		Address: input.Address,
	}

	if err := u.userRepo.CreateUser(&user, &customer); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			msg := "email sudah digunakan"
			constraint := strings.ToLower(pgErr.ConstraintName)
			switch {
			case strings.Contains(constraint, "email"):
				msg = "email sudah digunakan"
			}
			return model.UserRegisterResponse{}, &AppError{
				Code:    http.StatusConflict,
				Message: msg,
				Err:     err,
			}
		}
		return model.UserRegisterResponse{}, &AppError{
			Code:    http.StatusInternalServerError,
			Message: "gagal mendaftarkan customer",
			Err:     err,
		}
	}
	//ambil customers.id
	customerID := customer.Id

	//masukin service kirim email
	// 4. Kirim email konfirmasi secara asynchronous (Goroutine) setelah commit
	go func(email, name string) {
		subject := "Selamat Datang di BookRent!"
		body := fmt.Sprintf(
			"Halo %s,\n\nRegistrasi akun Anda di BookRent telah berhasil. Selamat menyewa buku dan komik favorit Anda!",
			name,
		)

		if err := service.SendEmail([]string{email}, subject, body); err != nil {
			// Catat error menggunakan logrus karena goroutine berjalan di background
			logrus.WithFields(logrus.Fields{
				"email": email,
				"error": err.Error(),
			}).Error("Gagal mengirim email konfirmasi registrasi")
		} else {
			logrus.WithField("email", email).Info("Email konfirmasi registrasi terkirim")
		}
	}(user.Email, customer.Name)

	return model.UserRegisterResponse{
		ID:               uint(customerID),
		Email:            user.Email,
		Name:             customer.Name,
		Phone:            customer.Phone,
		Address:          customer.Address,
		MembershipStatus: customer.MembershipStatus,
	}, nil

}

func (u *authUsecase) Login(input model.AuthInputLogin) (model.LoginResponse, error) {
	user, err := u.userRepo.GetUserByEmail(input.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.LoginResponse{}, &AppError{
				Code:    http.StatusUnauthorized,
				Message: "email belum terdaftar",
				Err:     err,
			}
		}
		return model.LoginResponse{}, &AppError{
			Code:    http.StatusInternalServerError,
			Message: "gagal mengambil data user",
			Err:     err,
		}
	}

	//ambil data customer buat ambil customer_id nya
	customer, err := u.userRepo.GetCustomerByEmail(input.Email)
	if err != nil {
		return model.LoginResponse{}, &AppError{
			Code:    http.StatusInternalServerError,
			Message: "gagal mengambil data customer",
			Err:     err,
		}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return model.LoginResponse{}, &AppError{
			Code:    http.StatusUnauthorized,
			Message: "password salah",
			Err:     err,
		}
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return model.LoginResponse{}, &AppError{
			Code:    http.StatusInternalServerError,
			Message: "konfigurasi server tidak valid",
			Err:     errors.New("JWT_SECRET is empty"),
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":     user.Id,
		"customer_id": customer.Id,
		"role":        user.Role,
		"exp":         time.Now().Add(time.Hour * 24 * 7).Unix(),
	})

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return model.LoginResponse{}, &AppError{
			Code:    http.StatusInternalServerError,
			Message: "gagal membuat token",
			Err:     err,
		}
	}

	var res model.LoginResponse
	res.Message = "login berhasil"
	res.Token = tokenString
	res.Data.Email = user.Email
	return res, nil
}

func (u *authUsecase) GetCustomerProfile(Id uint) (model.Customer, error) {
	customer, err := u.userRepo.GetCustomerByID(Id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Customer{}, &AppError{
				Code:    http.StatusNotFound,
				Message: "customer tidak ditemukan",
				Err:     err,
			}
		}
		return model.Customer{}, &AppError{
			Code:    http.StatusInternalServerError,
			Message: "gagal mengambil data customer",
			Err:     err,
		}
	}

	return model.Customer{
		UserId:           customer.UserId,
		Id:               customer.Id,
		Name:             customer.Name,
		Phone:            customer.Phone,
		Address:          customer.Address,
		Deposit:          customer.Deposit,
		MembershipStatus: customer.MembershipStatus,
		CreatedAt:        customer.CreatedAt,
	}, nil
}

func (u *authUsecase) TopUpDeposit(customerID int, input model.DepositTransactionsRequest) (model.DepositTransactions, error) {
	deposit := model.DepositTransactions{
		CustomerId: customerID,
		Amount:     float64(input.Amount),
		Type:       "topup",
	}

	if err := u.userRepo.TopUpDeposit(&deposit); err != nil {
		return model.DepositTransactions{}, &AppError{
			Code:    http.StatusInternalServerError,
			Message: "gagal update saldo",
			Err:     err,
		}
	}

	return deposit, nil
}

func (u *authUsecase) GetBook() ([]model.Book, error) {
	book, err := u.userRepo.GetBook()
	if err != nil {
		return nil, &AppError{
			Code:    http.StatusInternalServerError,
			Message: "gagal mengambil data book",
			Err:     err,
		}
	}
	return book, nil
}
