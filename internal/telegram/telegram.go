package telegram

import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "mime/multipart"
 "net/http"
 "os"
 "path/filepath"
 "strconv"
 "time"
)

// HTTPClient интерфейс для HTTP клиента (для тестирования)
type HTTPClient interface {
 Do(req *http.Request) (*http.Response, error)
}

// Bot структура для работы с Telegram API
type Bot struct {
 Token      string
 BaseURL    string
 HTTPClient HTTPClient
}

// calculateTimeout calculates appropriate timeout based on file size
// Default timeout is 30 seconds, with additional time for larger files
func calculateTimeout(fileSize int64) time.Duration {
 const baseTimeout = 30 * time.Second
 const bytesPerSecond = 1024 * 1024 // 1 MB/s as a baseline transfer rate
 const additionalTimeoutPerMB = time.Second

 // For files larger than 1MB, add extra timeout
 if fileSize > bytesPerSecond {
  additional := time.Duration(fileSize/bytesPerSecond) * additionalTimeoutPerMB
  return baseTimeout + additional
 }

 return baseTimeout
}

// NewBot создает новый экземпляр бота
func NewBot(token string, client HTTPClient) *Bot {
 if client == nil {
  client = &http.Client{
   Timeout: 30 * time.Second,
  }
 }

 return &Bot{
  Token:      token,
  BaseURL:    "https://api.telegram.org/bot" + token,
  HTTPClient: client,
 }
}

// SendMessage отправляет текстовое сообщение
func (b *Bot) SendMessage(ctx context.Context, chatID, message string, silent bool) error {
 payload := map[string]interface{}{
  "chat_id": chatID,
  "text":    message,
 }

 if silent {
  payload["disable_notification"] = true
 }

 jsonData, err := json.Marshal(payload)
 if err != nil {
  return fmt.Errorf("error preparing JSON: %w", err)
 }

 req, err := http.NewRequestWithContext(ctx, "POST", b.BaseURL+"/sendMessage", bytes.NewBuffer(jsonData))
 if err != nil {
  return fmt.Errorf("error creating request: %w", err)
 }
 req.Header.Set("Content-Type", "application/json")

 resp, err := b.HTTPClient.Do(req)
 if err != nil {
  return fmt.Errorf("error sending message: %w", err)
 }
 defer resp.Body.Close()

 if resp.StatusCode != http.StatusOK {
  body, _ := io.ReadAll(resp.Body)
  return fmt.Errorf("error sending message: status %d, response: %s", resp.StatusCode, string(body))
 }

 return nil
}

// SendDocument отправляет документ
func (b *Bot) SendDocument(ctx context.Context, chatID, content, caption string) error {
 var buf bytes.Buffer
 writer := multipart.NewWriter(&buf)

 // Добавляем chat_id
 err := writer.WriteField("chat_id", chatID)
 if err != nil {
  return fmt.Errorf("error writing chat_id: %w", err)
 }

 // Добавляем disable_notification
 err = writer.WriteField("disable_notification", "true")
 if err != nil {
  return fmt.Errorf("error writing disable_notification: %w", err)
 }

 // Добавляем caption
 err = writer.WriteField("caption", caption)
 if err != nil {
  return fmt.Errorf("error writing caption: %w", err)
 }

 // Создаем поле для файла
 part, err := writer.CreateFormFile("document", "data.txt")
 if err != nil {
  return fmt.Errorf("error creating form file: %w", err)
 }

 // Записываем содержимое
 _, err = part.Write([]byte(content))
 if err != nil {
  return fmt.Errorf("error writing file content: %w", err)
 }

 err = writer.Close()
 if err != nil {
  return fmt.Errorf("error closing writer: %w", err)
 }

 req, err := http.NewRequestWithContext(ctx, "POST", b.BaseURL+"/sendDocument", &buf)
 if err != nil {
  return fmt.Errorf("error creating request: %w", err)
 }
 req.Header.Set("Content-Type", writer.FormDataContentType())

 // Calculate timeout based on content length
 contentSize := int64(len(content))
 tempClient := &http.Client{
  Timeout: calculateTimeout(contentSize),
 }

 resp, err := tempClient.Do(req)
 if err != nil {
  return fmt.Errorf("error sending document: %w", err)
 }
 defer resp.Body.Close()

 if resp.StatusCode != http.StatusOK {
  body, _ := io.ReadAll(resp.Body)
  return fmt.Errorf("error sending document: status %d, response: %s", resp.StatusCode, string(body))
 }

 return nil
}

// SendFile отправляет файл по указанному пути с заданным типом медиа
func (b *Bot) SendFile(ctx context.Context, chatID, filePath, mediaType, caption string) error {
 file, err := os.Open(filePath)
 if err != nil {
  return fmt.Errorf("error opening file %s: %w", filePath, err)
 }
 defer file.Close()

 // Get file info to determine size for timeout calculation
 fileInfo, err := file.Stat()
 if err != nil {
  return fmt.Errorf("error getting file info %s: %w", filePath, err)
 }
 fileSize := fileInfo.Size()

 var endpoint string
 var fieldName string
 switch mediaType {
 case "photo":
  endpoint = "/sendPhoto"
  fieldName = "photo"
 case "audio":
  endpoint = "/sendAudio"
  fieldName = "audio"
 case "video":
  endpoint = "/sendVideo"
  fieldName = "video"
 case "document":
  endpoint = "/sendDocument"
  fieldName = "document"
 default:
  endpoint = "/sendDocument"
  fieldName = "document"
 }

 var buf bytes.Buffer
 writer := multipart.NewWriter(&buf)

 // Добавляем chat_id
 err = writer.WriteField("chat_id", chatID)
 if err != nil {
  return fmt.Errorf("error writing chat_id: %w", err)
 }

 // Добавляем disable_notification
 err = writer.WriteField("disable_notification", "true")
 if err != nil {
  return fmt.Errorf("error writing disable_notification: %w", err)
 }

 // Добавляем caption
 err = writer.WriteField("caption", caption)
 if err != nil {
  return fmt.Errorf("error writing caption: %w", err)
 }

 // Создаем поле для файла
 part, err := writer.CreateFormFile(fieldName, filepath.Base(filePath))
 if err != nil {
  return fmt.Errorf("error creating form file: %w", err)
 }

 // Копируем содержимое файла
 _, err = io.Copy(part, file)
 if err != nil {
  return fmt.Errorf("error copying file: %w", err)
 }

 err = writer.Close()
 if err != nil {
  return fmt.Errorf("error closing writer: %w", err)
 }

 req, err := http.NewRequestWithContext(ctx, "POST", b.BaseURL+endpoint, &buf)
 if err != nil {
  return fmt.Errorf("error creating request: %w", err)
 }
 req.Header.Set("Content-Type", writer.FormDataContentType())

 // Create a temporary HTTP client with dynamic timeout based on file size
 tempClient := &http.Client{
  Timeout: calculateTimeout(fileSize),
 }

 resp, err := tempClient.Do(req)
 if err != nil {
  return fmt.Errorf("error sending %s: %w", mediaType, err)
 }
 defer resp.Body.Close()

 if resp.StatusCode != http.StatusOK {
  body, _ := io.ReadAll(resp.Body)
  return fmt.Errorf("error sending %s: status %d, response: %s", mediaType, resp.StatusCode, string(body))
 }

 return nil
}

// MediaItem represents a single media item in a media group
type MediaItem struct {
 Type      string `json:"type"`
 Media     string `json:"media"`
 Caption   string `json:"caption,omitempty"`
 ParseMode string `json:"parse_mode,omitempty"`
}

// SendMediaGroup sends multiple photos or videos as a media group/album
// This version handles local files by uploading them as part of the multipart request
func (b *Bot) SendMediaGroup(ctx context.Context, chatID string, filePaths []string, silent bool) error {
 // Create media items with unique identifiers for local files
 mediaItems := make([]MediaItem, len(filePaths))
 var filesToUpload []*os.File
 var fileNames []string
 var totalSize int64

 // Open all files first to check for errors before proceeding
 for i, filePath := range filePaths {
  file, err := os.Open(filePath)
  if err != nil {
   // Close already opened files
   for _, f := range filesToUpload {
    f.Close()
   }
   return fmt.Errorf("error opening image file %s: %w", filePath, err)
  }
  filesToUpload = append(filesToUpload, file)
  fileNames = append(fileNames, filepath.Base(filePath))

  // Get file info to calculate total size for timeout
  fileInfo, err := file.Stat()
  if err != nil {
   for _, f := range filesToUpload {
    f.Close()
   }
   return fmt.Errorf("error getting file info %s: %w", filePath, err)
  }
  totalSize += fileInfo.Size()

  // Create media item with unique identifier for this file
  mediaItems[i] = MediaItem{
   Type:    "photo", // For now, assume all are photos
   Media:   "attach://file" + strconv.Itoa(i),
   Caption: filepath.Base(filePath),
  }
 }

 // Create multipart form
 var buf bytes.Buffer
 writer := multipart.NewWriter(&buf)

 // Add chat_id
 err := writer.WriteField("chat_id", chatID)
 if err != nil {
  for _, f := range filesToUpload {
   f.Close()
  }
  return fmt.Errorf("error writing chat_id: %w", err)
 }

 // Add disable_notification
 if silent {
  err = writer.WriteField("disable_notification", "true")
  if err != nil {
   for _, f := range filesToUpload {
    f.Close()
   }
   return fmt.Errorf("error writing disable_notification: %w", err)
  }
 }

 // Add media as JSON string
 mediaJson, err := json.Marshal(mediaItems)
 if err != nil {
  for _, f := range filesToUpload {
   f.Close()
  }
  return fmt.Errorf("error marshaling media items: %w", err)
 }
 err = writer.WriteField("media", string(mediaJson))
 if err != nil {
  for _, f := range filesToUpload {
   f.Close()
  }
  return fmt.Errorf("error writing media field: %w", err)
 }

 // Add each file
 for i, file := range filesToUpload {
  // Seek back to beginning of file
  file.Seek(0, 0)

  fileWriter, err := writer.CreateFormFile("file"+strconv.Itoa(i), fileNames[i])
  if err != nil {
   for _, f := range filesToUpload {
    f.Close()
   }
   return fmt.Errorf("error creating form file: %w", err)
  }

  _, err = io.Copy(fileWriter, file)
  if err != nil {
   for _, f := range filesToUpload {
    f.Close()
   }
   return fmt.Errorf("error copying file: %w", err)
  }
 }

 err = writer.Close()
 if err != nil {
  for _, f := range filesToUpload {
   f.Close()
  }
  return fmt.Errorf("error closing writer: %w", err)
 }

 // Close files after they've been copied
 for _, f := range filesToUpload {
  f.Close()
 }

 req, err := http.NewRequestWithContext(ctx, "POST", b.BaseURL+"/sendMediaGroup", &buf)
 if err != nil {
  return fmt.Errorf("error creating request for media group: %w", err)
 }
 req.Header.Set("Content-Type", writer.FormDataContentType())

 // Create a temporary HTTP client with dynamic timeout based on total file size
 tempClient := &http.Client{
  Timeout: calculateTimeout(totalSize),
 }

 resp, err := tempClient.Do(req)
 if err != nil {
  return fmt.Errorf("error sending media group: %w", err)
 }
 defer resp.Body.Close()

 if resp.StatusCode != http.StatusOK {
  body, _ := io.ReadAll(resp.Body)
  return fmt.Errorf("error sending media group: status %d, response: %s", resp.StatusCode, string(body))
 }

 return nil
}