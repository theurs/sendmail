package storage

import (
 "testing"
)

func TestMemoryStore(t *testing.T) {
 store := NewMemoryStore()

 // Тест сохранения и получения токена
 token := "test_token"
 err := store.SaveToken(token)
 if err != nil {
  t.Errorf("SaveToken() error = %v", err)
 }

 retrievedToken, err := store.GetToken()
 if err != nil {
  t.Errorf("GetToken() error = %v", err)
 }

 if retrievedToken != token {
  t.Errorf("GetToken() = %v, want %v", retrievedToken, token)
 }

 // Тест сохранения и получения target
 target := "123456"
 err = store.SaveTarget(target)
 if err != nil {
  t.Errorf("SaveTarget() error = %v", err)
 }

 retrievedTarget, err := store.GetTarget()
 if err != nil {
  t.Errorf("GetTarget() error = %v", err)
 }

 if retrievedTarget != target {
  t.Errorf("GetTarget() = %v, want %v", retrievedTarget, target)
 }

 // Тест получения несуществующего токена
 store = NewMemoryStore()
 _, err = store.GetToken()
 if err == nil {
  t.Error("GetToken() should return error for non-existent token")
 }

 // Тест DeleteAll
 store = NewMemoryStore()
 err = store.SaveToken("test_token")
 if err != nil {
  t.Errorf("SaveToken() error = %v", err)
 }
 err = store.SaveTarget("123456")
 if err != nil {
  t.Errorf("SaveTarget() error = %v", err)
 }

 // Проверяем, что значения установлены
 token, err = store.GetToken()
 if err != nil || token == "" {
  t.Error("Token should be available before DeleteAll")
 }

 target, err = store.GetTarget()
 if err != nil || target == "" {
  t.Error("Target should be available before DeleteAll")
 }

 // Вызываем DeleteAll
 err = store.DeleteAll()
 if err != nil {
  t.Errorf("DeleteAll() error = %v", err)
 }

 // Проверяем, что значения удалены
 _, err = store.GetToken()
 if err == nil {
  t.Error("GetToken() should return error after DeleteAll")
 }

 _, err = store.GetTarget()
 if err == nil {
  t.Error("GetTarget() should return error after DeleteAll")
 }
}

// TestNewPlatformStore tests that the platform-specific store creation works
func TestNewPlatformStore(t *testing.T) {
 store, err := NewPlatformStore()
 if err != nil {
  t.Fatalf("NewPlatformStore() error = %v", err)
 }

 // Test basic operations work
 token := "test_token"
 err = store.SaveToken(token)
 if err != nil {
  t.Errorf("SaveToken() error = %v", err)
 }

 retrievedToken, err := store.GetToken()
 if err != nil {
  t.Errorf("GetToken() error = %v", err)
 }

 if retrievedToken != token {
  t.Errorf("GetToken() = %v, want %v", retrievedToken, token)
 }

 // Test DeleteAll
 err = store.DeleteAll()
 if err != nil {
  t.Errorf("DeleteAll() error = %v", err)
 }

 // After DeleteAll, token should not be available
 _, err = store.GetToken()
 if err == nil {
  t.Error("GetToken() should return error after DeleteAll")
 }
}