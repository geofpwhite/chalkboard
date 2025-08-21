package main

import (
	"flag"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"runtime"

	"fortio.org/terminal/ansipixels"
)

func main() {
	// Force truecolor on windows for now.
	defaultTrueColor := (runtime.GOOS == "windows") || ansipixels.DetectColorMode().TrueColor
	truecolor := flag.Bool("truecolor", defaultTrueColor, "Use 24 bit colors")
	flag.Parse()
	ap := ansipixels.NewAnsiPixels(0)
	err := ap.Open()
	if err != nil {
		panic("can't open")
	}

	ap.TrueColor = *truecolor
	ap.MouseTrackingOn()
	ap.ClearScreen()
	// ap.HideCursor()
	img := image.NewRGBA(image.Rect(0, 0, ap.W, ap.H*2))
	defer func() {
		ap.MouseClickOff()
		ap.ShowCursor()
		ap.Restore()
		file, err := os.Create("output.png")
		if err != nil {
			panic("couldn't save to output")
		}
		err = png.Encode(file, img)
		if err != nil {
			panic("")
		}
	}()
	draw.Draw(img, img.Rect, &image.Uniform{color.Black}, image.Point{}, draw.Src)
	ap.OnResize = func() error {
		img = image.NewRGBA(image.Rect(0, 0, ap.W, ap.H*2))
		return nil
	}
	err = ap.ShowScaledImage(img)
	if err != nil {
		panic("")
	}
	for {
		_, err := ap.ReadOrResizeOrSignalOnce()
		if err != nil {
			panic("")
		}

		switch {
		case ap.LeftClick() || ap.LeftDrag():
			draw.Draw(img, image.Rect(ap.Mx-1, ap.My*2-2, ap.Mx+1, ap.My*2), &image.Uniform{color.White}, image.Point{}, draw.Src)
		case ap.RightClick() || ap.RightDrag():
			draw.Draw(img, image.Rect(ap.Mx-1, ap.My*2-1, ap.Mx+1, ap.My*2+1), &image.Uniform{color.Black}, image.Point{}, draw.Src)
		}
		ap.HideCursor()
		err = ap.ShowScaledImage(img)
		if err != nil {
			panic("")
		}
		ap.ShowCursor()
		ap.StartSyncMode()
		ap.MoveCursor(ap.Mx-1, ap.My-1)
		ap.EndSyncMode()

		if len(ap.Data) == 0 {
			continue
		}
		switch ap.Data[0] {
		case 'c', ' ':
			clear(img.Pix)
			draw.Draw(img, img.Rect, &image.Uniform{color.Black}, image.Point{}, draw.Src)
		case 'q':
			return
		}
	}
}
