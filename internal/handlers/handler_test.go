package handlers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"TzGolangJune/internal/handlers"
	service_mocks "TzGolangJune/internal/service/mocks"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
)

func TestHandlerScenarios(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name                 string
		body                 interface{}
		mock                 func(s *service_mocks.MockService)
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:                 "Неверный UUID",
			body:                 gin.H{"valletId": "bad-uuid", "operationType": "DEPOSIT", "amount": 100},
			mock:                 func(s *service_mocks.MockService) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"error":"Введен неверный UUID"}`,
		},
		{
			name:                 "Amount не число",
			body:                 gin.H{"valletId": "550e8400-e29b-41d4-a716-446655440000", "operationType": "DEPOSIT", "amount": "abc"},
			mock:                 func(s *service_mocks.MockService) {},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"error":"Ошибка записи данных"}`,
		},
		{
			name: "Успешный DEPOSIT",
			body: gin.H{"valletId": "550e8400-e29b-41d4-a716-446655440001", "operationType": "DEPOSIT", "amount": 100},
			mock: func(s *service_mocks.MockService) {
				s.EXPECT().CreateOperation(gomock.Any()).Return(nil)
			},
			expectedStatusCode:   http.StatusOK,
			expectedResponseBody: `{"status":"ok"}`,
		},
		{
			name: "Ошибка сервиса",
			body: gin.H{"valletId": "550e8400-e29b-41d4-a716-446655440002", "operationType": "WITHDRAW", "amount": 10},
			mock: func(s *service_mocks.MockService) {
				s.EXPECT().CreateOperation(gomock.Any()).Return(errors.New("Ошибка в создании запроса"))
			},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"error":"Ошибка в создании запроса"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSvc := service_mocks.NewMockService(ctrl)
			tt.mock(mockSvc)

			h := handlers.NewHandler(mockSvc)
			router := gin.Default()
			router.POST("/api/v1/wallet", h.CreateOperation)

			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatusCode {
				t.Errorf("ожидался код %d, но получен %d", tt.expectedStatusCode, w.Code)
			}

			if w.Body.String() != tt.expectedResponseBody {
				t.Errorf("ожидалось тело: %s, но получено: %s", tt.expectedResponseBody, w.Body.String())
			}
		})
	}
}
