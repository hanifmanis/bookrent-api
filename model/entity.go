package model

import (
	"time"
)

type User struct {
	Id       int    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Email    string `gorm:"column:email" json:"email"`
	Password string `gorm:"column:password" json:"password"`
	Role     string `gorm:"column:role;default:customer" json:"role"`
}

type Customer struct {
	Id               int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId           int       `gorm:"column:user_id" json:"user_id"`
	Name             string    `gorm:"column:name" json:"name"`
	Phone            string    `gorm:"column:phone" json:"phone"`
	Address          string    `gorm:"column:address" json:"address"`
	Deposit          float64   `gorm:"column:deposit" json:"deposit"`
	MembershipStatus string    `gorm:"column:membership_status;default:active" json:"membership_status"`
	CreatedAt        time.Time `gorm:"column:created_at" json:"created_at"`
}

type DepositTransactions struct {
	Id         int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CustomerId int       `gorm:"column:customer_id" json:"customer_id"`
	Amount     float64   `gorm:"column:amount" json:"amount"`
	Type       string    `gorm:"column:type" json:"type"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"created_at"`
}

func (DepositTransactions) TableName() string {
	return "deposit_transactions"
}

type Publisher struct {
	Id       int    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name     string `gorm:"column:name" json:"name"`
	Location string `gorm:"column:location" json:"location"`
	Email    string `gorm:"column:email" json:"email"`
}

type Categories struct {
	Id          int    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name        string `gorm:"column:name" json:"name"`
	Description string `gorm:"column:description" json:"description"`
}

func (Categories) TableName() string {
	return "categories"
}

type Book struct {
	Id             int     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title          string  `gorm:"column:title" json:"title"`
	Author         string  `gorm:"column:author" json:"author"`
	PublisherId    int     `gorm:"column:publisher_id" json:"publisher_id"`
	CategoryId     int     `gorm:"column:category_id" json:"category_id"`
	RentFee        float64 `gorm:"column:rent_fee" json:"rent_fee"`
	OwningStock    int     `gorm:"column:owning_stock" json:"owning_stock"`
	AvailableStock int     `gorm:"column:available_stock" json:"available_stock"`
}

type Rental struct {
	Id          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CustomerId  int       `gorm:"column:customer_id" json:"customer_id"`
	Status      string    `gorm:"column:status" json:"status"`
	StartDate   time.Time `gorm:"column:start_date" json:"start_date"`
	DueDate     time.Time `gorm:"column:due_date" json:"due_date"`
	TotalAmount float64   `gorm:"column:total_amount" json:"total_amount"`
}

type RentalItems struct {
	Id         int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	RentalId   int       `gorm:"column:rental_id" json:"rental_id"`
	BookId     int       `gorm:"column:book_id" json:"book_id"`
	Fee        float64   `gorm:"column:fee" json:"fee"`
	ReturnedAt time.Time `gorm:"column:returned_at" json:"returned_at"`
}

func (RentalItems) TableName() string {
	return "rental_items"
}

type Payment struct {
	Id         int     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	RentalId   int     `gorm:"column:rental_id" json:"rental_id"`
	CustomerId int     `gorm:"column:customer_id" json:"customer_id"`
	Amount     float64 `gorm:"column:amount" json:"amount"`
	Status     string  `gorm:"column:status" json:"status"`
	Method     string  `gorm:"column:method" json:"method"`
}
