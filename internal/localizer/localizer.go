package localizer

import (
 "os"
 "os/exec"
 "runtime"
 "strings"

 "golang.org/x/text/language"
 "golang.org/x/text/message"
)

// Printer глобальный принтер для локализации
var Printer *message.Printer

func init() {
 Initialize()
}

// Initialize инициализирует локализатор с определением языка системы
func Initialize() {
 // Определяем язык системы
 lang := os.Getenv("LANG")
 if lang == "" {
  lang = os.Getenv("LC_ALL")
 }
 if lang == "" {
  lang = os.Getenv("LC_MESSAGES")
 }

 // Для Windows пытаемся определить язык через PowerShell
 if runtime.GOOS == "windows" && lang == "" {
  // Используем PowerShell для получения текущей культуры
  // Это надежный способ получить язык в Windows
  cmd := exec.Command("powershell", "-Command", "[System.Globalization.CultureInfo]::CurrentCulture.Name")
  output, err := cmd.Output()
  if err == nil {
   lang = strings.TrimSpace(string(output))
  }
 }

 var tag language.Tag
 if strings.HasPrefix(lang, "ru") || strings.Contains(lang, "Russian") || lang == "ru-RU" {
  tag = language.Russian
 } else {
  tag = language.English
 }

 // Создаем принтер с тегом языка
 Printer = message.NewPrinter(tag)
}

// Примеры использования локализованных сообщений
func GetTokenSavedSuccessfully() string {
 return Printer.Sprintf("Token saved successfully")
}

func GetTargetSavedSuccessfully() string {
 return Printer.Sprintf("Target (ChatID) saved successfully")
}

func GetTokenDeletedSuccessfully() string {
 return Printer.Sprintf("Token deleted successfully")
}

func GetTargetDeletedSuccessfully() string {
 return Printer.Sprintf("Target (ChatID) deleted successfully")
}

func GetErrorDeletingToken(err error) string {
 return Printer.Sprintf("Error deleting token: %v", err)
}

func GetErrorDeletingTarget(err error) string {
 return Printer.Sprintf("Error deleting target (ChatID): %v", err)
}

func GetAllSettingsDeletedSuccessfully() string {
 return Printer.Sprintf("All settings deleted successfully")
}

func GetErrorDeletingAll(err error) string {
 return Printer.Sprintf("Error deleting all settings: %v", err)
}

func GetErrorParsingArguments(err error) string {
 return Printer.Sprintf("Error parsing arguments: %v", err)
}

func GetConfigValidationError(err error) string {
 return Printer.Sprintf("Configuration validation error: %v", err)
}

func GetErrorCreatingStorage(err error) string {
 return Printer.Sprintf("Error creating storage: %v", err)
}

func GetErrorSavingToken(err error) string {
 return Printer.Sprintf("Error saving token: %v", err)
}

func GetErrorSavingTarget(err error) string {
 return Printer.Sprintf("Error saving target (ChatID): %v", err)
}

func GetErrorGettingToken(err error) string {
 return Printer.Sprintf("Error getting token: %v", err)
}

func GetSaveTokenInstruction() string {
 return Printer.Sprintf("Please save token first using: sendtotelegram.exe --set-token YOUR_TOKEN_HERE")
}

func GetAppExecutionError(err error) string {
 return Printer.Sprintf("Application execution error: %v", err)
}

func GetHelpTitle() string {
 return Printer.Sprintf("SendMail - Utility for sending messages and files to Telegram")
}

func GetHelpUsage() string {
 return Printer.Sprintf("Usage:")
}

func GetHelpUsageExample() string {
 return Printer.Sprintf("  sendtotelegram.exe [options] [text from stdin]")
}

func GetHelpOptions() string {
 return Printer.Sprintf("Options:")
}

func GetHelpSetToken() string {
 return Printer.Sprintf("Set bot token")
}

func GetHelpSetTarget() string {
 return Printer.Sprintf("Set ChatID")
}

func GetHelpDeleteToken() string {
 return Printer.Sprintf("Delete saved token")
}

func GetHelpDeleteTarget() string {
 return Printer.Sprintf("Delete saved ChatID")
}

func GetHelpDeleteAll() string {
 return Printer.Sprintf("Delete all saved settings")
}

func GetHelpSendFile() string {
 return Printer.Sprintf("Send file as document")
}

func GetHelpSendImage() string {
 return Printer.Sprintf("Send image as photo")
}

func GetHelpSendAudio() string {
 return Printer.Sprintf("Send audio file")
}

func GetHelpSendVideo() string {
 return Printer.Sprintf("Send video file")
}

func GetHelpShowHelp() string {
 return Printer.Sprintf("Show this help message")
}

func GetHelpExamples() string {
 return Printer.Sprintf("Examples:")
}