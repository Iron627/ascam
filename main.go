package main

import (
	"ascam/utils"
	"bytes"
	"context"
	"fmt"
	"image/color"
	"image/jpeg"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/vladimirvivien/go4vl/device"
)

type greenTheme struct{}

func (m greenTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameForeground {
		return color.NRGBA{G: 255, A: 255}
	}
	if name == theme.ColorNameBackground {
		return color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (m greenTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m greenTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m greenTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

func main() {
	ascam := app.New()
	ascam.Settings().SetTheme(&greenTheme{})

	win := ascam.NewWindow("ascam")
	win.Resize(fyne.NewSize(1920, 1080))

	dev, err := device.Open("/dev/video0")
	if err != nil {
		fmt.Println(err)
		return
	}

	err = dev.Start(context.TODO())
	if err != nil {
		fmt.Println(err)
		return
	}

	asciiGrid := widget.NewTextGrid()

	saveBtn := widget.NewButtonWithIcon("", theme.MediaRecordIcon(), func() {
		content := asciiGrid.Text()
		filename := fmt.Sprintf("ascii_art_%d.txt", time.Now().Unix())
		err := os.WriteFile(filename, []byte(content), 0644)
		if err != nil {
			fmt.Println("Save failed:", err)
		}
	})
	saveBtn.Importance = widget.HighImportance

	btnContainer := container.NewGridWrap(fyne.NewSize(200, 80), saveBtn)

	sideBar := container.NewCenter(btnContainer)

	mainContent := container.NewBorder(nil, nil, nil, sideBar, asciiGrid)
	win.SetContent(mainContent)

	go func() {
		busy := false
		for frame := range dev.GetFrames() {
			if busy {
				continue
			}
			busy = true
			img, err := jpeg.Decode(bytes.NewReader(frame.Data))
			if err != nil {
				busy = false
				continue
			}

			resizedImg := utils.ResizeImage(img, 140, 60)
			grayImg := utils.NRGBAToGray(resizedImg)
			asciiArt := utils.ConvertToASCII(grayImg)

			fyne.Do(func() {
				asciiGrid.SetText(asciiArt)
				busy = false
			})
		}
	}()

	win.ShowAndRun()
}
