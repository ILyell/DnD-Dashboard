package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"log"
	"net"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/achetronic/wizgo/pkg/wizgo"
)

var mainWindow fyne.Window
var settingsWindow fyne.Window

func main() {
	ConnectDB()
	a := app.NewWithID("DndDashboard")
	mainWindow = a.NewWindow("Main")
	settingsWindow = a.NewWindow("Settings")

	mainWindow.SetContent(ShowMainContent())
	mainWindow.ShowAndRun()
}

func ShowMainContent() *fyne.Container {
	setupButton := widget.NewButton("Setup", func() {
		log.Println("tapped")
		mainWindow.SetContent(ShowSettings())
	})
	return container.NewVBox(
		setupButton,
	)
}

func ShowSettings() *fyne.Container {
	devices := container.NewVBox()
	status := widget.NewLabel("No devices found")
	findButton := widget.NewButton("Find Devices", nil)

	// Display a discovered device.
	addDevice := func(bulb DiscoveredBulb) {
		indicator := canvas.NewCircle(color.NRGBA{
			R: 0, G: 180, B: 0, A: 255,
		})
		indicator.Resize(fyne.NewSize(12, 12))
		pingButton := widget.NewButton("Ping", func() {
			go func() {
				client, err := wizgo.CreateWizClient(bulb.IP, wizPort)
				if err != nil {

				}
				_, err = client.Pulse()

				fyne.Do(func() {
					if err != nil {
						status.SetText("Offline / No ping reply")
					} else {
						status.SetText("Online")
					}
				})
			}()
		})
		addLightButton := widget.NewButton("Add Light", func() {
			nameWindow := fyne.CurrentApp().NewWindow("Add Light")
			input := widget.NewEntry()
			input.SetPlaceHolder("Enter light nameext...")
			saveButton := widget.NewButton("Save", func() {
				name := input.Text

				if name == "" {
					return
				}

				AddLight(name, bulb.IP, bulb.MAC)
				log.Println("Light saved:", name)
				nameWindow.Close()
			})
			nameWindow.SetContent(container.NewVBox(
				widget.NewLabel("Enter a name for this light:"),
				input,
				saveButton,
			))

			nameWindow.Resize(fyne.NewSize(300, 120))
			nameWindow.Show()
		})
		details := widget.NewLabel(fmt.Sprintf(
			"%s\nIP: %s\nMAC: %s",
			bulb.MAC,
			bulb.IP,
			bulb.MAC,
		))

		row := container.NewHBox(
			indicator,
			details,
			pingButton,
			addLightButton)

		devices.Add(row)
	}

	findButton.OnTapped = func() {
		findButton.Disable()
		status.SetText("Searching for WiZ devices...")
		devices.Objects = nil
		devices.Refresh()

		go func() {
			found, err := DiscoverLights(5 * time.Second)

			// Update Fyne widgets on the UI thread.
			fyne.Do(func() {
				defer findButton.Enable()

				if err != nil {
					status.SetText("Discovery failed")
					return
				}

				if len(found) == 0 {
					status.SetText("No devices found")
					return
				}
				var newDevice int
				for _, bulb := range found {
					if IsNewBulb(bulb) {
						continue
					}
					newDevice++
					addDevice(bulb)
				}

				status.SetText(fmt.Sprintf(
					"Found %d device(s) and %d new device(s)", len(found), newDevice,
				))
			})
		}()
	}

	backButton := widget.NewButton("Back", func() {
		mainWindow.SetContent(ShowMainContent())
	})

	header := container.NewHBox(
		widget.NewLabel("Device Settings"),
		layout.NewSpacer(),
		backButton,
	)

	return container.NewBorder(
		container.NewVBox(
			header,
			findButton,
			status,
		),
		nil, nil, nil,
		container.NewVScroll(devices),
	)
}

func ShowColorPicker() {
	picker := dialog.NewColorPicker(
		"Test",
		"Choose a color",
		func(c color.Color) {
			fmt.Println("Selected:", c)
		},
		mainWindow,
	)

	picker.Advanced = true
	picker.Show()
}

func setBroadcast(fd uintptr) error {
	return syscall.SetsockoptInt(
		syscall.Handle(fd),
		syscall.SOL_SOCKET,
		syscall.SO_BROADCAST,
		1,
	)
}

func DiscoverLights(wait time.Duration) ([]DiscoveredBulb, error) {
	// Find a local IPv4 address and network interface.
	// localIP, iface, err := getLocalIPv4()
	// if err != nil {
	// 	return nil, err
	// }

	// Bind to the WiZ UDP port to receive responses.
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{
		IP:   net.IPv4zero,
		Port: wizPort,
	})
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	// Enable UDP broadcast on the socket.
	raw, err := conn.SyscallConn()
	if err != nil {
		return nil, err
	}

	var socketErr error
	if err := raw.Control(func(fd uintptr) {
		socketErr = setBroadcast(fd)
	}); err != nil {
		return nil, err
	}
	if socketErr != nil {
		return nil, socketErr
	}

	message := map[string]any{
		"method": "registration",
		"params": map[string]any{
			"phoneMac": "AAAAAAAAAAAA",
			"register": false,
			"phoneIp":  "1.2.3.4",
			"id":       "1",
		},
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}

	broadcast := &net.UDPAddr{
		IP:   net.IPv4bcast,
		Port: wizPort,
	}

	found := make(map[string]DiscoveredBulb)
	deadline := time.Now().Add(wait)
	nextSend := time.Time{}

	for time.Now().Before(deadline) {
		now := time.Now()

		// Repeat the registration broadcast once per second.
		if !now.Before(nextSend) {
			if _, err := conn.WriteToUDP(payload, broadcast); err != nil {
				return nil, err
			}
			nextSend = now.Add(time.Second)
		}

		readDeadline := nextSend
		if deadline.Before(readDeadline) {
			readDeadline = deadline
		}
		_ = conn.SetReadDeadline(readDeadline)

		buf := make([]byte, 2048)
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return nil, err
		}

		var response registrationResponse
		if err := json.Unmarshal(buf[:n], &response); err != nil {
			continue
		}

		if response.Result.MAC == "" {
			continue
		}

		found[response.Result.MAC] = DiscoveredBulb{
			IP:  addr.IP.String(),
			MAC: response.Result.MAC,
		}
	}

	bulbs := make([]DiscoveredBulb, 0, len(found))
	for _, bulb := range found {
		bulbs = append(bulbs, bulb)
	}

	return bulbs, nil
}

func getLocalIPv4() (net.IP, *net.Interface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, nil, err
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 ||
			iface.Flags&net.FlagLoopback != 0 ||
			len(iface.HardwareAddr) == 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP

			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}

			if ip4 := ip.To4(); ip4 != nil {
				return ip4, &iface, nil
			}
		}
	}

	return nil, nil, fmt.Errorf("no suitable local IPv4 interface found")
}

const wizPort = 38899
