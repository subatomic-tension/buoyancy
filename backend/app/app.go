package backend

import (
	"io/fs"
	"time"

	"buoyancy/backend/infrastructure/database"
	"buoyancy/backend/infrastructure/logger"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func Run(assets fs.FS) {
	appLogger, closeLog, err := logger.Init()

	if err != nil {
		appLogger = logger.Fallback()
		logger.Error("initialise file logging", "error", err)
		closeLog = func() error { return nil }
	}
	appLogger = appLogger.With("component", "app")
	eventLogger := appLogger.With("component", "events")

	defer func() {
		if err := closeLog(); err != nil {
			logger.Error("close log file", "error", err)
		}
	}()

	db, err := database.InitDB()

	if err != nil {
		return
	}

	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("close database", "error", err)
		}
	}()

	appLogger.Info("application starting")
	application.RegisterEvent[string]("time")

	app := application.New(application.Options{
		Name:        "buoyancy",
		Description: "buoyancy desktop app",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Services: []application.Service{
			application.NewService(&ScreenRecord{}),
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Buoyancy",
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	stopEvents := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stopEvents:
				return
			case <-ticker.C:
			}
			if app.Event.Emit("time", time.Now().Format(time.RFC1123)) {
				eventLogger.Warn("time event cancelled by hook", "event", "time")
			}
		}
	}()

	if err := app.Run(); err != nil {
		logger.Error("application stopped with error", "error", err)
	}
	close(stopEvents)
}
