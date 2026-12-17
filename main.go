package main

import (
	"io/fs"
	"log"
	"os"
	"strconv"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/nrshafi/nanoclick-go/internal/config"
	"github.com/nrshafi/nanoclick-go/internal/guard"
	"github.com/nrshafi/nanoclick-go/internal/platform"
	"github.com/nrshafi/nanoclick-go/internal/services"
)

type wailsEventEmitter struct {
	app *application.App
}

func (e wailsEventEmitter) Emit(name string, data any) {
	if e.app != nil && e.app.Event != nil {
		e.app.Event.Emit(name, data)
	}
}

type wailsWindowController struct {
	mainWin    *application.WebviewWindow
	hudWin     *application.WebviewWindow
	overlayWin *application.WebviewWindow
	backend    platform.Backend
}

func (c *wailsWindowController) SetAlwaysOnTop(enabled bool) error {
	if c.mainWin != nil {
		c.mainWin.SetAlwaysOnTop(enabled)
	}
	return nil
}

func (c *wailsWindowController) ShowHUD() error {
	if c.hudWin != nil {
		c.hudWin.Show()
	}
	return nil
}

func (c *wailsWindowController) HideHUD() error {
	if c.hudWin != nil {
		c.hudWin.Hide()
	}
	return nil
}

func (c *wailsWindowController) ShowOverlay(mode services.OverlayMode) error {
	if c.overlayWin == nil {
		return nil
	}
	if c.backend != nil {
		vx, vy, vw, vh := c.backend.GetVirtualScreenBounds()
		if vw > 0 && vh > 0 {
			c.overlayWin.SetPosition(int(vx), int(vy))
			c.overlayWin.SetSize(int(vw), int(vh))
		}
	}
	isPicker := mode == services.OverlayPickCoordinates || mode == services.OverlayPickPixel
	c.overlayWin.SetIgnoreMouseEvents(!isPicker)
	c.overlayWin.Show()
	if isPicker {
		c.overlayWin.Focus()
	}
	return nil
}

func (c *wailsWindowController) HideOverlay() error {
	if c.overlayWin != nil {
		c.overlayWin.SetIgnoreMouseEvents(true)
		c.overlayWin.Hide()
	}
	return nil
}

func (c *wailsWindowController) MinimizeToTray() error {
	if c.mainWin != nil {
		c.mainWin.Hide()
	}
	return nil
}

func (c *wailsWindowController) FocusMainWindow() error {
	if c.mainWin != nil {
		c.mainWin.Show()
		c.mainWin.Focus()
	}
	return nil
}

func main() {
	// Handle out-of-process watchdog subcommand BEFORE initializing Wails v3.
	if len(os.Args) >= 3 && os.Args[1] == guard.WatchdogFlag {
		parentPID, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatalf("nanoclick-go watchdog: invalid parent PID %q: %v", os.Args[2], err)
		}
		if err := guard.RunWatchdog(parentPID, platform.NewBackend()); err != nil {
			log.Fatalf("nanoclick-go watchdog: %v", err)
		}
		os.Exit(0)
	}

	store, err := config.NewStore()
	if err != nil {
		log.Fatalf("nanoclick-go: initialize config store: %v", err)
	}

	backend := platform.NewBackend()
	rt, err := services.NewAppRuntime(store, backend, nil, nil)
	if err != nil {
		log.Fatalf("nanoclick-go: initialize runtime: %v", err)
	}

	// Spawn detached watchdog child process to rescue stuck buttons if we crash.
	watchdogProc, wdErr := guard.SpawnWatchdog(os.Getpid())
	if wdErr == nil && watchdogProc != nil {
		rt.SetWatchdogState(true, watchdogProc.Pid)
	} else {
		rt.SetWatchdogState(false, 0)
	}

	clickerSvc := services.NewClickerService(rt)
	macroSvc := services.NewMacroService(rt)
	configSvc := services.NewConfigService(rt)
	systemSvc := services.NewSystemService(rt)
	windowSvc := services.NewWindowService(rt)

	distFS, err := fs.Sub(frontendAssets, "frontend/dist")
	if err != nil {
		log.Fatalf("nanoclick-go: resolve embedded frontend/dist: %v", err)
	}

	var quitting atomic.Bool

	app := application.New(application.Options{
		Name:        "NanoClick Go",
		Description: "Precision Biomechanical Auto-Clicker & Macro Suite",
		Icon:        appIcon,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(distFS),
		},
		Services: []application.Service{
			application.NewService(clickerSvc),
			application.NewService(macroSvc),
			application.NewService(configSvc),
			application.NewService(systemSvc),
			application.NewService(windowSvc),
		},
		OnShutdown: func() {
			quitting.Store(true)
			rt.Shutdown()
			if watchdogProc != nil {
				_ = watchdogProc.Kill()
				_, _ = watchdogProc.Wait()
			}
		},
	})

	rt.SetEmitter(wailsEventEmitter{app: app})

	initialCfg := configSvc.GetConfig()

	// 1. Main application window.
	mainWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:        "main",
		Title:       "NanoClick Go",
		URL:         "/",
		Width:       1040,
		Height:      740,
		MinWidth:    900,
		MinHeight:   640,
		AlwaysOnTop: initialCfg.UI.AlwaysOnTop,
		Hidden:      initialCfg.UI.StartMinimized,
	})

	mainWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if quitting.Load() {
			return
		}
		if configSvc.GetConfig().UI.MinimizeToTray {
			e.Cancel()
			mainWin.Hide()
		}
	})

	// 2. Floating HUD window.
	hudWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:           "hud",
		Title:          "NanoClick HUD",
		URL:            "/hud.html",
		Width:          240,
		Height:         76,
		Frameless:      true,
		AlwaysOnTop:    true,
		DisableResize:  true,
		Hidden:         true,
		BackgroundType: application.BackgroundTypeTransparent,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
		},
	})

	// 3. Full-screen transparent ripple & picker overlay window.
	overlayWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:              "overlay",
		Title:             "NanoClick Overlay",
		URL:               "/overlay.html",
		Frameless:         true,
		AlwaysOnTop:       true,
		DisableResize:     true,
		Hidden:            true,
		IgnoreMouseEvents: true,
		BackgroundType:    application.BackgroundTypeTransparent,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
		},
	})

	rt.SetWindowController(&wailsWindowController{
		mainWin:    mainWin,
		hudWin:     hudWin,
		overlayWin: overlayWin,
		backend:    backend,
	})

	// System Tray + native menu.
	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip("NanoClick Go")
	tray.OnClick(func() {
		if mainWin.IsVisible() {
			mainWin.Hide()
		} else {
			mainWin.Show()
			mainWin.Focus()
		}
	})

	trayMenu := app.NewMenu()
	trayMenu.Add("Show NanoClick Go").OnClick(func(_ *application.Context) {
		mainWin.Show()
		mainWin.Focus()
	})
	trayMenu.Add("Start / Stop Clicking").OnClick(func(_ *application.Context) {
		_, _ = clickerSvc.Toggle()
	})
	trayMenu.Add("Emergency Stop").OnClick(func(_ *application.Context) {
		clickerSvc.EmergencyStop()
	})
	trayMenu.Add("Toggle HUD").OnClick(func(_ *application.Context) {
		if hudWin.IsVisible() {
			_ = windowSvc.HideHUD()
		} else {
			_ = windowSvc.ShowHUD()
		}
	})
	trayMenu.AddSeparator()
	trayMenu.Add("Quit").OnClick(func(_ *application.Context) {
		quitting.Store(true)
		app.Quit()
	})
	tray.SetMenu(trayMenu)

	// Start global hotkey hooks and foreground app-profile watcher.
	_ = rt.StartHooks()

	if initialCfg.UI.ShowHUD {
		hudWin.Show()
	}

	if err := app.Run(); err != nil {
		log.Fatalf("nanoclick-go: wails runtime error: %v", err)
	}
}
