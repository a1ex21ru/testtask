package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"testtask/internal/handlers/mocks"
	"testtask/internal/models"
)

func TestHandler_Insert(t *testing.T) {
	tests := []struct {
		name          string
		path          string
		requestBody   string
		expectedCode  int
		mockSetup     func(m *mocks.MockService)
		checkResponse func(t *testing.T, body []byte)
	}{
		{
			name:         "create new wallet success",
			path:         "/api/v1/wallet",
			requestBody:  `{"amount": 100, "operation_type": "DEPOSIT"}`,
			expectedCode: http.StatusCreated,
			mockSetup: func(m *mocks.MockService) {
				m.EXPECT().Validate(gomock.Any()).Return(nil)
				m.EXPECT().Create(gomock.Any(), gomock.Any()).
					Do(func(ctx context.Context, w *models.Wallet) {
						assert.Nil(t, w.ID, "ID should be set by handler")
						newID := uuid.New()
						w.ID = &newID
						assert.Equal(t, 100.0, w.Amount)
						assert.Equal(t, "DEPOSIT", w.OperationType)
					}).
					Return(nil)
			},
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				assert.NoError(t, err)

				data, ok := response["data"].(map[string]interface{})
				assert.True(t, ok, "response should contain 'data' field")

				assert.NotEmpty(t, data["wallet_id"], "wallet_id should be present")
				assert.Equal(t, 100.0, data["amount"])
				assert.Equal(t, "DEPOSIT", data["operation_type"])
			},
		}, {
			name:         "update existing wallet success",
			path:         "/api/v1/wallet",
			requestBody:  fmt.Sprintf(`{"wallet_id": "%s", "amount": 50, "operation_type": "WITHDRAW"}`, uuid.New().String()),
			expectedCode: http.StatusCreated,
			mockSetup: func(m *mocks.MockService) {
				m.EXPECT().Validate(gomock.Any()).Return(nil)
				m.EXPECT().Update(gomock.Any(), gomock.Any()).
					Do(func(ctx context.Context, w *models.Wallet) {
						assert.NotNil(t, w.ID, "ID should be present for update")
						assert.Equal(t, 50.0, w.Amount)
						assert.Equal(t, "WITHDRAW", w.OperationType)
					}).
					Return(nil)
			},
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				assert.NoError(t, err)

				data, ok := response["data"].(map[string]interface{})
				assert.True(t, ok)

				assert.NotEmpty(t, data["wallet_id"])
				assert.Equal(t, 50.0, data["amount"])
				assert.Equal(t, "WITHDRAW", data["operation_type"])
			},
		}, {
			name:         "validation error - invalid operation type",
			path:         "/api/v1/wallet",
			requestBody:  `{"amount": 100, "operation_type": "INVALID"}`,
			expectedCode: http.StatusBadRequest,
			mockSetup: func(m *mocks.MockService) {
				m.EXPECT().Validate(gomock.Any()).Return(errors.New("incorrect type of operation"))
			},
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				assert.NoError(t, err)

				errorMsg, ok := response["error"].(string)
				assert.True(t, ok)
				assert.Equal(t, "incorrect type of operation", errorMsg)
			},
		}, {
			name:         "validation error - negative amount",
			path:         "/api/v1/wallet",
			requestBody:  `{"amount": -100, "operation_type": "DEPOSIT"}`,
			expectedCode: http.StatusBadRequest,
			mockSetup: func(m *mocks.MockService) {
				m.EXPECT().Validate(gomock.Any()).Return(errors.New("amount cannot be negative"))
			},
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				assert.NoError(t, err)

				errorMsg, ok := response["error"].(string)
				assert.True(t, ok)
				assert.Equal(t, "amount cannot be negative", errorMsg)
			},
		}, {
			name:         "update error - wallet not found",
			path:         "/api/v1/wallet",
			requestBody:  fmt.Sprintf(`{"wallet_id": "%s", "amount": 50, "operation_type": "WITHDRAW"}`, uuid.New().String()),
			expectedCode: http.StatusInternalServerError,
			mockSetup: func(m *mocks.MockService) {
				m.EXPECT().Validate(gomock.Any()).Return(nil)
				m.EXPECT().Update(gomock.Any(), gomock.Any()).Return(errors.New("wallet not found"))
			},
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				assert.NoError(t, err)

				errorMsg, ok := response["error"].(string)
				assert.True(t, ok)
				assert.Equal(t, "wallet not found", errorMsg)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockServ := mocks.NewMockService(ctrl)
			h := NewHandler(mockServ)

			router := gin.New()
			router.POST(tt.path, h.Insert)

			tt.mockSetup(mockServ)

			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code, "status code mismatch")

			if tt.checkResponse != nil {
				tt.checkResponse(t, w.Body.Bytes())
			}
		})
	}
}

func TestHandler_Get(t *testing.T) {
	tests := []struct {
		name          string
		uuidParam     string
		expectedCode  int
		mockSetup     func(m *mocks.MockService)
		checkResponse func(t *testing.T, body []byte)
	}{
		{
			name:         "get wallet success",
			uuidParam:    uuid.New().String(),
			expectedCode: http.StatusOK,
			mockSetup: func(m *mocks.MockService) {
				walletID := uuid.New()
				m.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(&models.Wallet{
					ID:            &walletID,
					Amount:        100,
					OperationType: "DEPOSIT",
				}, nil)
			},
			checkResponse: func(t *testing.T, body []byte) {
				var response map[string]interface{}
				err := json.Unmarshal(body, &response)
				assert.NoError(t, err)

				data := response["data"].(map[string]interface{})
				assert.NotEmpty(t, data["wallet_id"])
				assert.Equal(t, 100.0, data["amount"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockServ := mocks.NewMockService(ctrl)
			h := NewHandler(mockServ)

			router := gin.New()
			router.GET("/api/v1/wallets/:uuid", h.Get)

			tt.mockSetup(mockServ)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/"+tt.uuidParam, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(t, w.Body.Bytes())
			}
		})
	}
}
