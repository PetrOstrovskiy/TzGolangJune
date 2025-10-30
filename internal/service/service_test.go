package service_test

import (
	"gorm.io/gorm"
	"testing"

	"TzGolangJune/internal/models"
	repository_mocks "TzGolangJune/internal/repository/mocks"
	"TzGolangJune/internal/service"

	"github.com/golang/mock/gomock"
)

// Полный набор юнит-тестов для сервиса
func TestCreateOperation_AllScenarios(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := repository_mocks.NewMockRepository(ctrl)
	svc := service.NewService(repo)

	tests := []struct {
		name                string
		op                  *models.WalletOperation
		mock                func()
		expectedStatusCode  int
		expectedRequestBody string
	}{
		{
			name: "успешный депозит на существующий кошелек",
			op: &models.WalletOperation{
				ValletId:      "uuid-dep-1",
				OperationType: "DEPOSIT",
				Amount:        100,
			},
			mock: func() {
				repo.EXPECT().GetBalance("uuid-dep-1").Return(&models.Wallet{Id: "uuid-dep-1", Balance: 50}, nil)
				repo.EXPECT().CreateOperation(gomock.Any(), gomock.Any()).Return(nil)
			},
			expectedStatusCode:  200,
			expectedRequestBody: `{"id":"uuid-dep-1","operationType":"DEPOSIT"}`,
		},
		{
			name: "успешный withdraw (достаточно средств)",
			op: &models.WalletOperation{
				ValletId:      "uuid-wd-1",
				OperationType: "WITHDRAW",
				Amount:        30,
			},
			mock: func() {
				repo.EXPECT().GetBalance("uuid-wd-1").Return(&models.Wallet{Id: "uuid-wd-1", Balance: 100}, nil)
				repo.EXPECT().CreateOperation(gomock.Any(), gomock.Any()).Return(nil)
			},
			expectedStatusCode:  200,
			expectedRequestBody: `{"id":"uuid-wd-1","operationType":"WITHDRAW"}`,
		},
		{
			name: "WITHDRAW при недостатке средств",
			op: &models.WalletOperation{
				ValletId:      "uuid-wd-2",
				OperationType: "WITHDRAW",
				Amount:        200,
			},
			mock: func() {
				repo.EXPECT().GetBalance("uuid-wd-2").Return(&models.Wallet{Id: "uuid-wd-2", Balance: 50}, nil)
			},
			expectedStatusCode:  400,
			expectedRequestBody: `Недостаточно средств на балансе`,
		},
		{
			name: "DEPOSIT при отсутствии кошелька — создаётся новый",
			op: &models.WalletOperation{
				ValletId:      "uuid-new-1",
				OperationType: "DEPOSIT",
				Amount:        500,
			},
			mock: func() {
				repo.EXPECT().GetBalance("uuid-new-1").Return(nil, gorm.ErrRecordNotFound)
				repo.EXPECT().CreateOperation(gomock.Any(), gomock.Any()).Return(nil)
			},
			expectedStatusCode:  200,
			expectedRequestBody: `{"id":"uuid-new-1","operationType":"DEPOSIT"}`,
		},
		{
			name: "неверный тип операции",
			op: &models.WalletOperation{
				ValletId:      "uuid-badtype",
				OperationType: "TRANSFER",
				Amount:        10,
			},
			mock:                func() {},
			expectedStatusCode:  400,
			expectedRequestBody: `Неверный тип операции`,
		},
		{
			name: "amount <= 0",
			op: &models.WalletOperation{
				ValletId:      "uuid-neg",
				OperationType: "DEPOSIT",
				Amount:        -10,
			},
			mock:                func() {},
			expectedStatusCode:  400,
			expectedRequestBody: `Поле Amount должно быть больше 0`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()
			err := svc.CreateOperation(tt.op)

			// проверяем код ответа и тело ошибки через expectedStatusCode и expectedRequestBody
			if tt.expectedStatusCode == 200 && err != nil {
				t.Errorf("не ожидалась ошибка, но пришла: %v", err)
			}
			if tt.expectedStatusCode != 200 {
				if err == nil {
					t.Errorf("ожидалась ошибка, но её нет")
				} else if err.Error() != tt.expectedRequestBody {
					t.Errorf("ожидалась ошибка: %s, но пришла: %s", tt.expectedRequestBody, err.Error())
				}
			}
		})
	}
}
