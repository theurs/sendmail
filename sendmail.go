package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"sendmail/internal/app"
	"sendmail/internal/config"
	"sendmail/internal/localizer"
	"sendmail/internal/storage"
	"sendmail/internal/telegram"

	// Импортируем пакет locales для активации переводов
	_ "sendmail/locales"
)

func ShowHelp() {
	localizer.Printer.Println(localizer.GetHelpTitle())
	localizer.Printer.Println("")
	localizer.Printer.Println(localizer.GetHelpUsage())
	localizer.Printer.Println(localizer.GetHelpUsageExample())
	localizer.Printer.Println("")
	localizer.Printer.Println(localizer.GetHelpOptions())
	localizer.Printer.Println("  --set-token TOKEN      " + localizer.GetHelpSetToken())
	localizer.Printer.Println("  --set-target TARGET    " + localizer.GetHelpSetTarget())
	localizer.Printer.Println("  --delete-token         " + localizer.GetHelpDeleteToken())
	localizer.Printer.Println("  --delete-target        " + localizer.GetHelpDeleteTarget())
	localizer.Printer.Println("  --delete-all           " + localizer.GetHelpDeleteAll())
	localizer.Printer.Println("  -f FILE                " + localizer.GetHelpSendFile())
	localizer.Printer.Println("  -i IMAGE               " + localizer.GetHelpSendImage())
	localizer.Printer.Println("  -a AUDIO               " + localizer.GetHelpSendAudio())
	localizer.Printer.Println("  -v VIDEO               " + localizer.GetHelpSendVideo())
	localizer.Printer.Println("  -h, --help             " + localizer.GetHelpShowHelp())
	localizer.Printer.Println("")
	localizer.Printer.Println(localizer.GetHelpExamples())
	localizer.Printer.Println("  echo \"Hello\" | sendtotelegram.exe")
	localizer.Printer.Println("  sendtotelegram.exe -f document.pdf -i image.jpg")
	localizer.Printer.Println("  sendtotelegram.exe --set-token YOUR_TOKEN")
}

func main() {
	localizer.Initialize()

	cfg, err := config.ParseFlags(os.Args)
	if err != nil {
		localizer.Printer.Println(localizer.GetErrorParsingArguments(err))
		os.Exit(1)
	}

	if cfg.ShowHelp {
		ShowHelp()
		os.Exit(0)
	}

	err = cfg.Validate()
	if err != nil {
		localizer.Printer.Println(localizer.GetConfigValidationError(err))
		os.Exit(1)
	}

	store, err := storage.NewPlatformStore()
	if err != nil {
		localizer.Printer.Println(localizer.GetErrorCreatingStorage(err))
		os.Exit(1)
	}

	if cfg.SetToken != "" {
		err = store.SaveToken(cfg.SetToken)
		if err != nil {
			localizer.Printer.Println(localizer.GetErrorSavingToken(err))
			os.Exit(1)
		}
		localizer.Printer.Println(localizer.GetTokenSavedSuccessfully())
		os.Exit(0)
	}

	if cfg.SetTarget != "" {
		err = store.SaveTarget(cfg.SetTarget)
		if err != nil {
			localizer.Printer.Println(localizer.GetErrorSavingTarget(err))
			os.Exit(1)
		}
		localizer.Printer.Println(localizer.GetTargetSavedSuccessfully())
		os.Exit(0)
	}

	if cfg.DeleteToken {
		err = store.DeleteToken()
		if err != nil {
			localizer.Printer.Println(localizer.GetErrorDeletingToken(err))
			os.Exit(1)
		}
		localizer.Printer.Println(localizer.GetTokenDeletedSuccessfully())
		os.Exit(0)
	}

	if cfg.DeleteTarget {
		err = store.DeleteTarget()
		if err != nil {
			localizer.Printer.Println(localizer.GetErrorDeletingTarget(err))
			os.Exit(1)
		}
		localizer.Printer.Println(localizer.GetTargetDeletedSuccessfully())
		os.Exit(0)
	}

	if cfg.DeleteAll {
		err = store.DeleteAll()
		if err != nil {
			localizer.Printer.Println(localizer.GetErrorDeletingAll(err))
			os.Exit(1)
		}
		localizer.Printer.Println(localizer.GetAllSettingsDeletedSuccessfully())
		os.Exit(0)
	}

	token, err := store.GetToken()
	if err != nil {
		localizer.Printer.Println(localizer.GetErrorGettingToken(err))
		localizer.Printer.Println(localizer.GetSaveTokenInstruction())
		os.Exit(1)
	}

	bot := telegram.NewBot(token, nil)
	application := app.New(store, bot)

	hasFiles := len(cfg.Files) > 0 || len(cfg.Images) > 0 || len(cfg.Audios) > 0 || len(cfg.Videos) > 0

	var input io.Reader
	stdinInfo, errStat := os.Stdin.Stat()
	if errStat == nil && hasFiles {
		if stdinInfo.Mode()&os.ModeCharDevice != 0 {
			input = strings.NewReader("")
		} else {
			input = os.Stdin
		}
	} else {
		input = os.Stdin
	}

	// Создаем контекст с возможностью отмены по сигналу
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Настройка обработки сигналов для корректного завершения
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		localizer.Printer.Println("Received interrupt signal, shutting down...")
		cancel()
	}()

	err = application.Run(ctx, input, cfg)
	if err != nil {
		localizer.Printer.Println(localizer.GetAppExecutionError(err))
		os.Exit(1)
	}

	// Успешное завершение
	os.Exit(0)
}
