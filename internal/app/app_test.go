package app

import (
 "context"
 "fmt"
 "os"
 "path/filepath"
 "sendmail/internal/config"
 "strings"
 "testing"
)

// MockStorage реализует интерфейс storage.CredentialStore для тестирования
type MockStorage struct {
 token     string
 target    string
 saveToken error
 saveTarget error
 getToken  error
 getTarget error
 deleteToken error
 deleteTarget error
 deleteAll error
}

func (m *MockStorage) SaveToken(token string) error {
 m.token = token
 return m.saveToken
}

func (m *MockStorage) GetToken() (string, error) {
 return m.token, m.getToken
}

func (m *MockStorage) DeleteToken() error {
 m.token = ""
 return m.deleteToken
}

func (m *MockStorage) DeleteAll() error {
 m.token = ""
 m.target = ""
 return m.deleteAll
}

func (m *MockStorage) SaveTarget(target string) error {
 m.target = target
 return m.saveTarget
}

func (m *MockStorage) GetTarget() (string, error) {
 return m.target, m.getTarget
}

func (m *MockStorage) DeleteTarget() error {
 m.target = ""
 return m.deleteTarget
}

// MockBot реализует интерфейс telegram.Bot для тестирования
type MockBot struct {
 SendMessageFunc   func(ctx context.Context, chatID, message string, silent bool) error
 SendDocumentFunc  func(ctx context.Context, chatID, content, caption string) error
 SendFileFunc      func(ctx context.Context, chatID, filePath, mediaType, caption string) error
 SendMediaGroupFunc func(ctx context.Context, chatID string, filePaths []string, silent bool) error
 sendMessageCalls  int
 sendDocumentCalls int
 sendFileCalls     int
 sendMediaGroupCalls int
}

func (m *MockBot) SendMessage(ctx context.Context, chatID, message string, silent bool) error {
 m.sendMessageCalls++
 if m.SendMessageFunc != nil {
  return m.SendMessageFunc(ctx, chatID, message, silent)
 }
 return nil
}

func (m *MockBot) SendDocument(ctx context.Context, chatID, content, caption string) error {
 m.sendDocumentCalls++
 if m.SendDocumentFunc != nil {
  return m.SendDocumentFunc(ctx, chatID, content, caption)
 }
 return nil
}

func (m *MockBot) SendFile(ctx context.Context, chatID, filePath, mediaType, caption string) error {
 m.sendFileCalls++
 if m.SendFileFunc != nil {
  return m.SendFileFunc(ctx, chatID, filePath, mediaType, caption)
 }
 return nil
}

func (m *MockBot) SendMediaGroup(ctx context.Context, chatID string, filePaths []string, silent bool) error {
 m.sendMediaGroupCalls++
 if m.SendMediaGroupFunc != nil {
  return m.SendMediaGroupFunc(ctx, chatID, filePaths, silent)
 }
 return nil
}

func TestApp_Run_SetToken(t *testing.T) {
 mockStore := &MockStorage{}
 mockBot := &MockBot{}

 app := New(mockStore, mockBot)

 config := config.Config{
  SetToken: "test_token",
 }

 input := strings.NewReader("")
 err := app.Run(context.Background(), input, config)

 if err != nil {
  t.Errorf("Run() error = %v", err)
 }

 if mockStore.token != "test_token" {
  t.Errorf("Token was not saved correctly, got %v", mockStore.token)
 }

 // Проверяем, что бот не использовался
 if mockBot.sendMessageCalls > 0 || mockBot.sendDocumentCalls > 0 || mockBot.sendFileCalls > 0 {
  t.Error("Bot methods were called when setting token")
 }
}

func TestApp_Run_SetTarget(t *testing.T) {
 mockStore := &MockStorage{}
 mockBot := &MockBot{}

 app := New(mockStore, mockBot)

 config := config.Config{
  SetTarget: "123456",
 }

 input := strings.NewReader("")
 err := app.Run(context.Background(), input, config)

 if err != nil {
  t.Errorf("Run() error = %v", err)
 }

 if mockStore.target != "123456" {
  t.Errorf("Target was not saved correctly, got %v", mockStore.target)
 }

 // Проверяем, что бот не использовался
 if mockBot.sendMessageCalls > 0 || mockBot.sendDocumentCalls > 0 || mockBot.sendFileCalls > 0 {
  t.Error("Bot methods were called when setting target")
 }
}

func TestApp_Run_SendText(t *testing.T) {
 mockStore := &MockStorage{
  token:  "test_token",
  target: "123456",
 }
 mockBot := &MockBot{}

 app := New(mockStore, mockBot)

 config := config.Config{}
 input := strings.NewReader("Hello, world!")

 err := app.Run(context.Background(), input, config)

 if err != nil {
  t.Errorf("Run() error = %v", err)
 }

 // App sends a combined message with username@sendmail header and content
 if mockBot.sendMessageCalls != 1 {
  t.Errorf("SendMessage was called %d times, expected 1 (combined message)", mockBot.sendMessageCalls)
 }

 if mockBot.sendDocumentCalls != 0 {
  t.Errorf("SendDocument was called %d times, expected 0", mockBot.sendDocumentCalls)
 }
}

func TestApp_Run_SendLongTextAsDocument(t *testing.T) {
 mockStore := &MockStorage{
  token:  "test_token",
  target: "123456",
 }
 mockBot := &MockBot{}

 app := New(mockStore, mockBot)

 // Создаем текст длиннее 4096 символов
 longText := strings.Repeat("a", 5000)
 config := config.Config{}
 input := strings.NewReader(longText)

 err := app.Run(context.Background(), input, config)

 if err != nil {
  t.Errorf("Run() error = %v", err)
 }

 // App sends combined message as document due to length (with username@sendmail header + long content)
 if mockBot.sendMessageCalls != 0 { // No regular message calls
  t.Errorf("SendMessage was called %d times, expected 0", mockBot.sendMessageCalls)
 }

 if mockBot.sendDocumentCalls != 1 { // Combined message goes as document
  t.Errorf("SendDocument was called %d times, expected 1 (combined message)", mockBot.sendDocumentCalls)
 }
}

func TestApp_Run_SendFiles(t *testing.T) {
 // Create temporary files for the test
 tempDir := t.TempDir()
 file1 := filepath.Join(tempDir, "file1.txt")
 file2 := filepath.Join(tempDir, "file2.txt")
 image := filepath.Join(tempDir, "image.jpg")
 audio := filepath.Join(tempDir, "audio.mp3")
 video := filepath.Join(tempDir, "video.mp4")

 // Create the files
 for _, file := range []string{file1, file2, image, audio, video} {
  err := os.WriteFile(file, []byte("test content"), 0644)
  if err != nil {
   t.Fatalf("Failed to create test file: %v", err)
  }
 }

 mockStore := &MockStorage{
  token:  "test_token",
  target: "123456",
 }
 mockBot := &MockBot{}

 app := New(mockStore, mockBot)

 config := config.Config{
  Files:  []string{file1, file2},
  Images: []string{image},
  Audios: []string{audio},
  Videos: []string{video},
 }

 input := strings.NewReader("")
 err := app.Run(context.Background(), input, config)

 if err != nil {
  t.Errorf("Run() error = %v", err)
 }

 // App sends combined message with header and text (though text is empty in this test)
 if mockBot.sendMessageCalls != 1 { // Combined message
  t.Errorf("SendMessage was called %d times, expected 1 (combined message)", mockBot.sendMessageCalls)
 }

 // Проверяем, что отправлены все файлы (2 документа + 1 фото + 1 аудио + 1 видео = 5)
 expectedFileCalls := 5 // 2 документа + 1 изображение + 1 аудио + 1 видео
 if mockBot.sendFileCalls != expectedFileCalls {
  t.Errorf("SendFile was called %d times, expected %d", mockBot.sendFileCalls, expectedFileCalls)
 }
}

func TestApp_Run_GetTokenError(t *testing.T) {
 mockStore := &MockStorage{
  getToken:  fmt.Errorf("token error"),  // Ошибка при получении токена
 }
 mockBot := &MockBot{}

 app := New(mockStore, mockBot)

 config := config.Config{}
 input := strings.NewReader("test")

 err := app.Run(context.Background(), input, config)

 if err == nil {
  t.Error("Run() should return error when getting token fails")
 }
}

func TestApp_Run_GetTargetError(t *testing.T) {
 mockStore := &MockStorage{
  token:     "test_token",
  getTarget: fmt.Errorf("target error"),  // Ошибка при получении target
 }
 mockBot := &MockBot{}

 app := New(mockStore, mockBot)

 config := config.Config{}
 input := strings.NewReader("test")

 err := app.Run(context.Background(), input, config)

 if err == nil {
  t.Error("Run() should return error when getting target fails")
 }
}

func TestRuneCount(t *testing.T) {
 tests := []struct {
  input    string
  expected int
 }{
  {"hello", 5},
  {"привет", 6},
  {"hello привет", 12}, // "hello привет" = 12 рун: h-e-l-l-o- -п-р-и-в-е-т
  {"", 0},
  {"a", 1},
  {"🎉", 1}, // эмодзи - одна руна
  {"café", 4}, // "café" = 4 руны: c-a-f-é
 }

 for _, test := range tests {
  result := runeCount(test.input)
  if result != test.expected {
   t.Errorf("runeCount(%q) = %d; expected %d", test.input, result, test.expected)
  }
 }
}

func TestConvertFromConsoleEncoding(t *testing.T) {
 // Тест с UTF-8 текстом
 utf8Text := []byte("hello")
 result := convertFromConsoleEncoding(utf8Text)
 if result != "hello" {
  t.Errorf("convertFromConsoleEncoding(%q) = %s; expected %s", utf8Text, result, "hello")
 }

 // Тест с уже валидным UTF-8 - должен вернуться без изменений
 validUtf8 := []byte("hello world")
 result = convertFromConsoleEncoding(validUtf8)
 if result != "hello world" {
  t.Errorf("convertFromConsoleEncoding(valid UTF-8) = %s; expected %s", result, "hello world")
 }
 
 // Для тестирования не-UTF-8 байтов просто проверим, что функция не паникует
 cp866LikeBytes := []byte{0x80, 0x81, 0x82} // не-UTF-8 байты
 result = convertFromConsoleEncoding(cp866LikeBytes)
 if result == "" {
  t.Log("convertFromConsoleEncoding returned empty string for non-UTF-8 bytes")
 }
}

func TestHeaderFormat(t *testing.T) {
 // Create a mock bot to capture the message sent
 mockStore := &MockStorage{
  token:  "test_token",
  target: "123456",
 }

 capturedMessage := ""
 mockBot := &MockBot{
  SendMessageFunc: func(ctx context.Context, chatID, message string, silent bool) error {
   capturedMessage = message
   return nil
  },
 }

 app := New(mockStore, mockBot)

 // Create test text
 testText := "Hello, world!"
 config := config.Config{}
 input := strings.NewReader(testText)

 err := app.Run(context.Background(), input, config)

 if err != nil {
  t.Errorf("Run() error = %v", err)
 }

 // Verify that a message was sent
 if mockBot.sendMessageCalls != 1 {
  t.Errorf("SendMessage was called %d times, expected 1", mockBot.sendMessageCalls)
 }

 // Verify the format of the message
 // Should be "user@hostname:\n\nHello, world!"
 if !strings.Contains(capturedMessage, "@") {
  t.Error("Message should contain @ symbol")
 }

 if !strings.Contains(capturedMessage, ":\n\n") {
  t.Error("Message should contain :\\n\\n separator")
 }

 // Check that the original text is present after the header
 parts := strings.SplitN(capturedMessage, ":\n\n", 2)
 if len(parts) != 2 {
  t.Error("Message should have header and content separated by :\\n\\n")
 } else {
  headerPart := parts[0]
  contentPart := parts[1]

  if !strings.Contains(headerPart, "@") {
   t.Error("Header part should contain @ symbol")
  }

  if contentPart != testText {
   t.Errorf("Content part = %q, expected %q", contentPart, testText)
  }
 }
}