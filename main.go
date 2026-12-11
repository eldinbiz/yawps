package main

import (
	"embed"
	"io/fs"
	"os"
	"strings"

	"yawps/pkg/cli"
	"yawps/pkg/engines/golang"
	"yawps/pkg/engines/php"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/composer"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:src/gui/renderer
var rawAssets embed.FS

func main() {
	args := os.Args[1:]
	isGui := len(args) == 0 || (len(args) > 0 && (strings.EqualFold(args[0], "gui") || strings.EqualFold(args[0], "ui")))

	if !isGui {
		attachParentConsole()
	}

	// 1. Verify Windows 10+
	platform.AssertWindows10OrAbove(isGui)

	// 2. Build multi-engine workspace registry & run idempotent legacy migration
	paths := platform.DefaultPaths()
	env := platform.DefaultEnvManager()
	junctions := platform.NewDefaultJunctionOps()

	reg := rt.NewRegistry(paths, env, junctions)
	phpEng := php.NewEngine(paths, env, junctions)
	goEng := golang.NewEngine(paths, env, junctions)
	compTool := composer.NewTool(reg)

	reg.RegisterEngine(phpEng)
	reg.RegisterEngine(goEng)
	reg.RegisterTool(compTool)
	reg.RunStartupMigration()

	// 3. Handle CLI commands if non-GUI arguments are provided
	if !isGui {
		handled, exitCode := cli.Run(reg, phpEng, goEng, compTool, args)
		if handled {
			if exitCode != 0 {
				os.Exit(exitCode)
			}
			return
		}
	}

	// 4. Launch Wails GUI Desktop Window
	app := NewApp(reg, phpEng, goEng, compTool)

	assets, err := fs.Sub(rawAssets, "src/gui/renderer")
	if err != nil {
		println("Error preparing web assets:", err.Error())
		return
	}

	err = wails.Run(&options.App{
		Title:     "YAWPS - YAWPS Ain't a Windows PHP-only Switcher",
		Width:     1100,
		Height:    780,
		MinWidth:  900,
		MinHeight: 640,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 245, G: 242, B: 235, A: 1}, // #f5f2eb
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
			Theme:                windows.SystemDefault,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
