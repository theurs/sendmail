package telegram

import (
 "context"
 "net/http"
 "net/http/httptest"
 "testing"
)

// MockHTTPClient реализует HTTPClient интерфейс для тестирования
type MockHTTPClient struct {
 DoFunc func(req *http.Request) (*http.Response, error)
}

func (m *MockHTTPClient) Do(req *http.Request) (*http.Response, error) {
 return m.DoFunc(req)
}

func TestSendMessage(t *testing.T) {
 tests := []struct {
  name           string
  responseStatus int
  responseBody   string
  expectError    bool
 }{
  {
   name:           "success",
   responseStatus: http.StatusOK,
   responseBody:   `{"ok": true}`,
   expectError:    false,
  },
  {
   name:           "error response",
   responseStatus: http.StatusBadRequest,
   responseBody:   `{"ok": false, "description": "Bad Request"}`,
   expectError:    true,
  },
 }

 for _, tt := range tests {
  t.Run(tt.name, func(t *testing.T) {
   // Создаем мок-сервер
   server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(tt.responseStatus)
    w.Write([]byte(tt.responseBody))
   }))
   defer server.Close()

   // Извлекаем токен из URL сервера
   token := "test_token"
   bot := &Bot{
    Token:   token,
    BaseURL: server.URL, // используем URL мок-сервера
    HTTPClient: &MockHTTPClient{
     DoFunc: func(req *http.Request) (*http.Response, error) {
      // Перенаправляем запрос на мок-сервер
      resp, err := http.DefaultClient.Do(req)
      return resp, err
     },
    },
   }

   err := bot.SendMessage(context.Background(), "123456", "test message", true)

   if (err != nil) != tt.expectError {
    t.Errorf("SendMessage() error = %v, expectError %v", err, tt.expectError)
   }
  })
 }
}

func TestSendDocument(t *testing.T) {
 tests := []struct {
  name           string
  responseStatus int
  responseBody   string
  expectError    bool
 }{
  {
   name:           "success",
   responseStatus: http.StatusOK,
   responseBody:   `{"ok": true}`,
   expectError:    false,
  },
  {
   name:           "error response",
   responseStatus: http.StatusBadRequest,
   responseBody:   `{"ok": false, "description": "Bad Request"}`,
   expectError:    true,
  },
 }

 for _, tt := range tests {
  t.Run(tt.name, func(t *testing.T) {
   // Создаем мок-сервер
   server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(tt.responseStatus)
    w.Write([]byte(tt.responseBody))
   }))
   defer server.Close()

   // Извлекаем токен из URL сервера
   token := "test_token"
   bot := &Bot{
    Token:   token,
    BaseURL: server.URL, // используем URL мок-сервера
    HTTPClient: &MockHTTPClient{
     DoFunc: func(req *http.Request) (*http.Response, error) {
      // Перенаправляем запрос на мок-сервер
      resp, err := http.DefaultClient.Do(req)
      return resp, err
     },
    },
   }

   err := bot.SendDocument(context.Background(), "123456", "test content", "test.txt")

   if (err != nil) != tt.expectError {
    t.Errorf("SendDocument() error = %v, expectError %v", err, tt.expectError)
   }
  })
 }
}

func TestNewBot(t *testing.T) {
 token := "test_token"
 bot := NewBot(token, nil)
 
 if bot.Token != token {
  t.Errorf("NewBot() Token = %v, want %v", bot.Token, token)
 }
 
 if bot.HTTPClient == nil {
  t.Error("NewBot() HTTPClient should not be nil")
 }
 
 // Тест с кастомным HTTP клиентом
 mockClient := &MockHTTPClient{}
 bot2 := NewBot(token, mockClient)
 
 if bot2.HTTPClient != mockClient {
  t.Error("NewBot() should use provided HTTPClient")
 }
}