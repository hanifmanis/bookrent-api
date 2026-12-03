package repository

import (
	"bookrent-api/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(user *model.User, customer *model.Customer) error
	GetCustomerByEmail(email string) (model.Customer, error)
	GetUserByEmail(email string) (model.User, error)
	GetCustomerByID(Id uint) (model.Customer, error)
	TopUpDeposit(depositTransactions *model.DepositTransactions) error
	GetBook() ([]model.Book, error)
	// GetUserByID(userID uint) (model.Users, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(user *model.User, customer *model.Customer) error {
	// return r.db.Create(user).Error
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		logrus.Info("insert ke table user udah")

		//relasikan user.id ke customers.user_id
		customer.UserId = user.Id

		if err := tx.Create(&customer).Error; err != nil {
			return err
		}

		return nil
	})

}

func (r *userRepository) GetCustomerByEmail(email string) (model.Customer, error) {
	var customer model.Customer
	err := r.db.Raw(`select c.id
		from customers c
		join users u on c.user_id = u.id
		where u.email = ?`, email).First(&customer).Error
	return customer, err
}

func (r *userRepository) GetUserByEmail(email string) (model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return user, err
}

func (r *userRepository) GetCustomerByID(Id uint) (model.Customer, error) {
	var customer model.Customer
	err := r.db.Where("user_id = ?", Id).First(&customer).Error
	return customer, err
}

func (r *userRepository) TopUpDeposit(depositTransactions *model.DepositTransactions) error {
	// return r.db.Create(depositTransactions).Error
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&depositTransactions).Error; err != nil {
			return err
		}
		logrus.Info("insert ke table depositTransactions udah")

		//relasikan identifier
		// customer.Id = depositTransactions.CustomerId

		if err := tx.Model(&model.Customer{}).Where("id = ?", depositTransactions.CustomerId).Update("deposit", gorm.Expr("deposit + ?", depositTransactions.Amount)).Error; err != nil {
			return err
		}
		logrus.Info("update deposit ke table customer udah")
		return nil
	})
}

func (r *userRepository) GetBook() ([]model.Book, error) {
	var book []model.Book
	err := r.db.Find(&book).Error
	return book, err
}
