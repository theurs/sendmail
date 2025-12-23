package app

import (
 "context"
 "fmt"
 "io"
 "os"
 "unicode/utf8"

 "sendmail/internal/config"
 "sendmail/internal/storage"
 "golang.org/x/text/encoding/charmap"
)

// BotInterface интерфейс для бота, чтобы можно было использовать моки в тестах
type BotInterface interface {
 SendMessage(ctx context.Context, chatID, message string, silent bool) error
 SendDocument(ctx context.Context, chatID, content, caption string) error
 SendFile(ctx context.Context, chatID, filePath, mediaType, caption string) error
 SendMediaGroup(ctx context.Context, chatID string, filePaths []string, silent bool) error
}

// App основная структура приложения
type App struct {
 Store storage.CredentialStore
 Bot   BotInterface
}

// New создает новый экземпляр приложения
func New(store storage.CredentialStore, bot BotInterface) *App {
 return &App{
  Store: store,
  Bot:   bot,
 }
}

// Run запускает основную логику приложения
func (a *App) Run(ctx context.Context, input io.Reader, config config.Config) error {
 // Если указан токен для установки
 if config.SetToken != "" {
  return a.Store.SaveToken(config.SetToken)
 }

 // Если указан target для установки
 if config.SetTarget != "" {
  return a.Store.SaveTarget(config.SetTarget)
 }

 // Получаем токен и target
 _, err := a.Store.GetToken()
 if err != nil {
  return err
 }

 target, err := a.Store.GetTarget()
 if err != nil {
  return err
 }

 // Читаем текст из input
 textBytes, err := io.ReadAll(input)
 if err != nil {
  return err
 }

 // Преобразуем кодировку, если находимся в Windows
 text := convertFromConsoleEncoding(textBytes)

 // Получаем имя пользователя и хоста
 username := os.Getenv("USERNAME") // For Windows
 if username == "" {
  username = os.Getenv("USER") // For Unix-like systems
 }
 if username == "" {
  username = "unknown" // Fallback if neither is available
 }

 hostname, err := os.Hostname()
 if err != nil {
  hostname = "unknown" // Fallback if hostname cannot be retrieved
 }

 // Формируем комбинированный заголовок и текст
 combinedText := fmt.Sprintf("%s@%s:\n\n", username, hostname)
 if len(text) > 0 {
  combinedText += text
 }

 // Проверяем длину текста и отправляем соответствующим способом
 if runeCount(combinedText) > 4096 {
  err = a.Bot.SendDocument(ctx, target, combinedText, "document.txt")
  if err != nil {
   return err
  }
 } else {
  err = a.Bot.SendMessage(ctx, target, combinedText, true)
  if err != nil {
   return err
  }
 }

 // Проверяем существование и размер файлов перед отправкой
 const maxFileSize int64 = 50 * 1024 * 1024 // 50 МБ - максимальный размер файла для Telegram бота

 for _, filePath := range config.Files {
  fileInfo, err := os.Stat(filePath)
  if os.IsNotExist(err) {
   return fmt.Errorf("file does not exist: %s", filePath)
  }
  if err != nil {
   return fmt.Errorf("error accessing file %s: %w", filePath, err)
  }
  if fileInfo.Size() > maxFileSize {
   return fmt.Errorf("file is too large (max 50MB): %s (size: %d bytes)", filePath, fileInfo.Size())
  }
 }
 for _, imagePath := range config.Images {
  fileInfo, err := os.Stat(imagePath)
  if os.IsNotExist(err) {
   return fmt.Errorf("image file does not exist: %s", imagePath)
  }
  if err != nil {
   return fmt.Errorf("error accessing image file %s: %w", imagePath, err)
  }
  if fileInfo.Size() > maxFileSize {
   return fmt.Errorf("image file is too large (max 50MB): %s (size: %d bytes)", imagePath, fileInfo.Size())
  }
 }
 for _, audioPath := range config.Audios {
  fileInfo, err := os.Stat(audioPath)
  if os.IsNotExist(err) {
   return fmt.Errorf("audio file does not exist: %s", audioPath)
  }
  if err != nil {
   return fmt.Errorf("error accessing audio file %s: %w", audioPath, err)
  }
  if fileInfo.Size() > maxFileSize {
   return fmt.Errorf("audio file is too large (max 50MB): %s (size: %d bytes)", audioPath, fileInfo.Size())
  }
 }

 for _, videoPath := range config.Videos {
  fileInfo, err := os.Stat(videoPath)
  if os.IsNotExist(err) {
   return fmt.Errorf("video file does not exist: %s", videoPath)
  }
  if err != nil {
   return fmt.Errorf("error accessing video file %s: %w", videoPath, err)
  }
  if fileInfo.Size() > maxFileSize {
   return fmt.Errorf("video file is too large (max 50MB): %s (size: %d bytes)", videoPath, fileInfo.Size())
  }
 }

 // Отправляем файлы (всегда, если они указаны)
 for _, filePath := range config.Files {
  err = a.Bot.SendFile(ctx, target, filePath, "document", filePath)
  if err != nil {
   return err
  }
 }

 // Отправляем изображения как медиагруппу, если их больше одного
 if len(config.Images) > 1 {
  err = a.Bot.SendMediaGroup(ctx, target, config.Images, true) // silent = true
  if err != nil {
   return err
  }
 } else if len(config.Images) == 1 {
  // Если только одно изображение, отправляем как обычное фото
  err = a.Bot.SendFile(ctx, target, config.Images[0], "photo", config.Images[0])
  if err != nil {
   return err
  }
 }

 // Отправляем аудио
 for _, audioPath := range config.Audios {
  err = a.Bot.SendFile(ctx, target, audioPath, "audio", audioPath)
  if err != nil {
   return err
  }
 }

 // Отправляем видео
 for _, videoPath := range config.Videos {
  err = a.Bot.SendFile(ctx, target, videoPath, "video", videoPath)
  if err != nil {
   return err
  }
 }

 return nil
}

// convertFromConsoleEncoding конвертирует байты из кодировки консоли Windows в UTF-8
func convertFromConsoleEncoding(data []byte) string {
 // 1. Сначала проверяем, является ли входной поток уже валидным UTF-8.
 // Это важно, если пользователь использовал chcp 65001.
 if utf8.Valid(data) {
  return string(data)
 }

 // 2. Приоритет 1: CP866 (OEM Russian).
 // Это стандартная кодировка для cmd.exe в русской Windows.
 // Именно её использует команда echo по умолчанию.
 decoder := charmap.CodePage866.NewDecoder()
 convertedBytes, err := decoder.Bytes(data)
 if err == nil {
  return string(convertedBytes)
 }

 // 3. Приоритет 2: Windows-1251 (ANSI Russian).
 // Если декодирование в CP866 не удалось (маловероятно), пробуем 1251.
 decoder = charmap.Windows1251.NewDecoder()
 convertedBytes, err = decoder.Bytes(data)
 if err == nil {
  return string(convertedBytes)
 }

 // 4. Если ничего не подошло, возвращаем как есть
 return string(data)
}

// runeCount возвращает количество рун (символов) в строке
func runeCount(s string) int {
 return len([]rune(s))
}