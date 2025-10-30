package models

type WalletOperation struct {
	ValletId      string  `json:"valletId" gorm:"type:uuid;primaryKey"`
	OperationType string  `json:"operationType"`
	Amount        float64 `json:"amount"`
}

type Wallet struct {
	Id      string  `json:"valletId" gorm:"primaryKey;column:id"`
	Balance float64 `json:"balance"`
}
