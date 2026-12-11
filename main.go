package main

import (
	"embed"
	"engachoMadori/backend"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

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
	}
	return dirPath, nil
}

func main() {

	directory, err := setupAppDirectory()
	if err != nil {
		log.Fatal(err)
	}

	// setup logger
	f, err := os.OpenFile(filepath.Join(directory, "logfile.txt"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	slog.SetDefault(slog.New(slog.NewTextHandler(f, nil)))

	graphics := &backend.Gfx{}
	lvls := &backend.Levels{Directory: directory}

	app := application.New(application.Options{
		Name:        "Engacho! Madori",
		Description: "Create your own Engacho! levels",
		// closing via the window's close button closes the window before user input
		// due to this, leaving commented out for now
		/* ShouldQuit: func() bool {
			if !lvls.UnsavedModifications() {
				return true
			}
			shouldQuit := false
			dialog := application.Get().Dialog.Question().
				SetTitle("Unsaved changes").
				SetMessage("You still have unsaved changes. What would you like to do?")

			quit := dialog.AddButton("Quit")
			cancel := dialog.AddButton("Cancel")
			dialog.SetDefaultButton(cancel)
			dialog.SetCancelButton(cancel)

			quit.OnClick(func() { shouldQuit = true })
			dialog.Show()
			return shouldQuit
		}, */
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

	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu) // macOS only
	}

	if runtime.GOOS == "windows" {
		app.Window.NewWithOptions(application.WebviewWindowOptions{
			UseApplicationMenu: true,
		})
	}

	fileMenu := menu.AddSubmenu("File")
	fileMenu.Add("Open").SetAccelerator("CmdOrCtrl+O").OnClick(func(ctx *application.Context) {
		path, err := app.Dialog.OpenFile().SetTitle("Select rom").AddFilter("WonderSwan rom file", "*.ws").PromptForSingleSelection()
		if err != nil {
			slog.Error(err.Error())
			app.Dialog.Error().SetMessage("failed to open file").Show()
			return
		}

		romIO, err := backend.NewRomIO(path)
		if err != nil {
			slog.Error(err.Error())
			app.Dialog.Error().SetMessage(fmt.Sprintf("failed to open file:\n%s", err.Error())).Show()
			return
		}
		lvls.RomIO = romIO
		graphics.RomIO = romIO

		if err := graphics.InitGfx(); err != nil {
			slog.Error(err.Error())
			app.Dialog.Error().SetMessage("failed to initialize level graphics").Show()
			return
		}
		if err := graphics.InitSprites(); err != nil {
			slog.Error(err.Error())
			app.Dialog.Error().SetMessage("failed to initialize character graphics").Show()
			return
		}
		if err := lvls.InitTable(); err != nil {
			slog.Error(err.Error())
			app.Dialog.Error().SetMessage("failed to initialize level data").Show()
			return
		}
		app.Event.Emit("sprites_processed", graphics.Sprites)
		app.Event.Emit("room_options", backend.RoomOrder)
		app.Event.Emit("default_level", lvls.Table["14"]["f8072"])
	})

	app.Menu.Set(menu)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Engacho! Madori",
		Width:            890,
		Height:           610,
		MinWidth:         675,
		MinHeight:        510,
		BackgroundColour: application.NewRGB(27, 38, 54),
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
