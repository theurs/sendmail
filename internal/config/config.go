package config

import (
 "fmt"
)

// Config структура для хранения конфигурации приложения
type Config struct {
 SetToken string
 SetTarget string
 DeleteToken bool
 DeleteTarget bool
 DeleteAll bool
 ShowHelp bool
 Files []string
 Images []string
 Audios []string
 Videos []string
}

// ParseFlags парсит аргументы командной строки и возвращает конфигурацию
func ParseFlags(args []string) (Config, error) {
 var config Config

 // Проверяем специальные команды
 if len(args) > 1 {
  if (args[1] == "-set-token" || args[1] == "--set-token") && len(args) > 2 {
   config.SetToken = args[2]
   return config, nil
  } else if (args[1] == "-set-target" || args[1] == "--set-target") && len(args) > 2 {
   config.SetTarget = args[2]
   return config, nil
  } else if args[1] == "-delete-token" || args[1] == "--delete-token" {
   config.DeleteToken = true
   return config, nil
  } else if args[1] == "-delete-target" || args[1] == "--delete-target" {
   config.DeleteTarget = true
   return config, nil
  } else if args[1] == "-delete-all" || args[1] == "--delete-all" {
   config.DeleteAll = true
   return config, nil
  } else if args[1] == "-help" || args[1] == "--help" || args[1] == "-h" {
   return Config{ShowHelp: true}, nil
  }
 }

 // Если не служебные команды, парсим обычные аргументы
 config.Files, config.Images, config.Audios, config.Videos = parseArgs(args[1:])

 return config, nil
}

// parseArgs разбирает аргументы командной строки на файлы разных типов
func parseArgs(args []string) ([]string, []string, []string, []string) {
 var files, images, audios, videos []string

 for i := 0; i < len(args); i++ {
  arg := args[i]
  if arg == "-f" && i+1 < len(args) {
   files = append(files, args[i+1])
   i++ // пропускаем следующий аргумент
  } else if arg == "-i" && i+1 < len(args) {
   images = append(images, args[i+1])
   i++ // пропускаем следующий аргумент
  } else if arg == "-a" && i+1 < len(args) {
   audios = append(audios, args[i+1])
   i++ // пропускаем следующий аргумент
  } else if arg == "-v" && i+1 < len(args) {
   videos = append(videos, args[i+1])
   i++ // пропускаем следующий аргумент
  }
 }

 return files, images, audios, videos
}

// Validate проверяет валидность конфигурации
func (c Config) Validate() error {
 if c.SetToken != "" && c.SetTarget != "" {
  return fmt.Errorf("cannot set both token and target at the same time")
 }
 if c.DeleteToken && c.DeleteTarget {
  return fmt.Errorf("cannot delete both token and target at the same time")
 }
 if (c.SetToken != "" || c.SetTarget != "") && (c.DeleteToken || c.DeleteTarget || c.DeleteAll) {
  return fmt.Errorf("cannot set and delete at the same time")
 }
 if c.DeleteAll && (c.DeleteToken || c.DeleteTarget) {
  return fmt.Errorf("cannot use delete-all with specific delete commands")
 }
 return nil
}