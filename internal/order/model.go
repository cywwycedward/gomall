package order

import "time"

type Status string

const (
	StatusPending   Status = "pending"
	StatusPaid      Status = "paid"
	StatusCancelled Status = "cancelled"
)

type Order struct {
	ID          int64
	UserID      int64
	Status      Status
	TotalAmount int64
	CreatedAt   time.Time
	// 声明一对多关联，GORM Preload("Items") 依赖 foreignKey 匹配外键
	Items []Item `gorm:"foreignKey:OrderID" json:"items"`
}

type Item struct {
	OrderID     int64
	ProductID   int64
	ProductName string
	UnitPrice   int64
	Quantity    int32
}

type CreateItem struct {
	ProductID int64
	Quantity  int32
}

type CreateInput struct {
	UserID int64
	Items  []CreateItem
}
