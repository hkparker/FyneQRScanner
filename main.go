package main

import (
	"bytes"
	_ "embed"
	"image"
	"log"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/sensor"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

//go:embed qr-guide.png
var guideBytes []byte

func main() {
	a := app.New()
	w := a.NewWindow("QR Scanner")

	cameraDevice, isCameraDevice := fyne.CurrentDevice().(sensor.CameraDevice)
	if !isCameraDevice {
		log.Fatal("cannot launch on a non-camera device")
	}

	size := float32(400)

	videoStream := &canvas.Image{
		FillMode: canvas.ImageFillCover,
	}
	videoStream.Resize(fyne.Size{size, size})
	videoStream.SetMinSize(fyne.Size{size, size})

	guide := canvas.NewImageFromReader(bytes.NewReader(guideBytes), "qr-guide.png")
	guide.Translucency = 0.5
	guide.Resize(fyne.Size{size, size})
	guide.SetMinSize(fyne.Size{size, size})

	scanner := make(chan image.Image)
	qrReader := qrcode.NewQRCodeReader()
	var dialogOpen atomic.Bool
	go func() {
		for frame := range scanner {
			bmp, err := gozxing.NewBinaryBitmapFromImage(frame)
			if err == nil {
				result, err := qrReader.Decode(bmp, nil)
				if err == nil {
					fyne.Do(func() {
						if dialogOpen.Load() {
							return
						}
						dialogOpen.Store(true)

						cameraDevice.StopPreview()
						d := dialog.NewInformation("Scanned", result.GetText(), w)
						d.SetOnClosed(func() {
							dialogOpen.Store(false)
							cameraDevice.StartPreview()
						})
						d.Show()

					})
				}
			}
		}
	}()

	preview := cameraDevice.Preview()
	go func() {
		for img := range preview {
			fyne.Do(func() {
				videoStream.Image = img
				videoStream.Refresh()
			})
			select {
			case scanner <- img:
			default:
			}
		}
	}()

	a.Lifecycle().SetOnEnteredForeground(func() {
		cameraDevice.StartPreview()
	})
	a.Lifecycle().SetOnExitedForeground(func() {
		cameraDevice.StopPreview()
	})

	w.SetContent(container.NewCenter(container.NewStack(
		videoStream,
		guide,
	)))

	w.ShowAndRun()
}
