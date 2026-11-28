package main

import (
	"embed"
	"engachoMadori/backend"
	"fmt"
	"os"
	"path/filepath"

	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

const RESOURCE_DIR_NAME = ".engachoMadori"

func setupAppDirectory() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	dirPath := filepath.Join(homeDir, RESOURCE_DIR_NAME)
	_, err = os.Stat(dirPath)
	if os.IsNotExist(err) {
		if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
			return "", err
		}
	} else if err != nil {
		fmt.Println("already exists")
	}
	return dirPath, nil
}

func main() {

	directory, err := setupAppDirectory()
	if err != nil {
		panic(err)
	}

	graphics := &backend.Gfx{}
	lvls := &backend.Levels{Directory: directory}

	app := application.New(application.Options{
		Name:        "Engacho! Madori",
		Description: "Create your own Engacho! levels",
		Services: []application.Service{
			application.NewService(lvls),
			application.NewService(graphics),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	menu := app.NewMenu()
	menu.Add("Quit").OnClick(func(ctx *application.Context) {
		app.Quit()
	})

	fileMenu := menu.AddSubmenu("File")
	fileMenu.Add("Open").SetAccelerator("CmdOrCtrl+O").OnClick(func(ctx *application.Context) {
		path, err := app.Dialog.OpenFile().SetTitle("Select rom").AddFilter("WonderSwan rom file", "*.ws").PromptForSingleSelection()
		if err != nil {
			panic(err)
		}

		romIO, err := backend.NewRomIO(path)
		if err != nil {
			panic(err)
		}
		lvls.RomIO = romIO
		graphics.RomIO = romIO

		if err := graphics.InitGfx(); err != nil {
			//slog.Error("failed to initialize assets", "err", err)
			panic(err)
			return
		}
		if err := graphics.InitSprites(); err != nil {
			//slog.Error("failed to initialize assets", "err", err)
			panic(err)
			return
		}
		if err := lvls.InitTable(); err != nil {
			//slog.Error("failed to initialize levels", "err", err)
			panic(err)
			return
		}
		// sprites doubles with dev reload
		app.Event.Emit("sprites_processed", graphics.Sprites)
		app.Event.Emit("room_options", backend.RoomOrder)
		app.Event.Emit("default_level", lvls.Table["14"]["f8072"])
	})

	app.Menu.Set(menu)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "Engacho! Madori",
		Width:     890,
		Height:    605,
		MinWidth:  675,
		MinHeight: 510,
		/*Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},*/
		BackgroundColour: application.NewRGB(27, 38, 54),
	})

	// Run the application. This blocks until the application has been exited.
	// If an error occurred while running the application, log it and exit.
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
