package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func toSnakeCase(name string) string {
	name = strings.ReplaceAll(name, " ", "_")
	return strings.ToLower(name)
}

func invertImage(inputPath string, outputPath string) error {
	file, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	img, err := png.Decode(file)
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	newImg := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			newImg.Set(x, y, color.RGBA{
				R: uint8(255 - (r >> 8)),
				G: uint8(255 - (g >> 8)),
				B: uint8(255 - (b >> 8)),
				A: uint8(a >> 8),
			})
		}
	}

	err = os.MkdirAll(filepath.Dir(outputPath), os.ModePerm)
	if err != nil {
		return err
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return png.Encode(outFile, newImg)
}

func main() {
	inputRoot := "input"
	outputRoot := "output"

	err := filepath.WalkDir(inputRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && strings.ToLower(filepath.Ext(path)) == ".png" {
			relPath, _ := filepath.Rel(inputRoot, path)

			fileName := filepath.Base(relPath)
			ext := filepath.Ext(fileName)
			nameOnly := strings.TrimSuffix(fileName, ext)
			finalFileName := toSnakeCase(nameOnly) + ext

			// Yeni çıktı yolu
			outputPath := filepath.Join(outputRoot, filepath.Dir(relPath), finalFileName)

			fmt.Printf("Loading: %s -> %s\n", path, outputPath)
			err := invertImage(path, outputPath)
			if err != nil {
				fmt.Printf("Error (%s): %v\n", path, err)
			}
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Scan error: %v\n", err)
	} else {
		fmt.Println("Success!")
	}
}
