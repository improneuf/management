package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/xuri/excelize/v2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

const sheetID = "1YSMO-AS_A_N8Zvn6dscxgJVwJZtICTLy3unhdXmQ4_g"
const sheetName = "Autumn 2026"

type Workshop struct {
	Date                            time.Time
	Title, Facilitator, Room, Image string
}

func readWorkshops(f *excelize.File) ([]Workshop, error) {
	rows, err := f.GetRows(sheetName, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, err
	}
	var workshops []Workshop
	for i, row := range rows {
		if i == 0 || len(row) < 4 || strings.TrimSpace(row[3]) == "" {
			continue
		}
		cell := strings.TrimSpace(row[0])
		if cell == "" {
			continue
		}
		var date time.Time
		if strings.Count(cell, ".") == 1 {
			date, err = time.Parse("2.1.2006", cell+".2026")
		}
		for _, layout := range []string{"2006-01-02", "02.01.2006", "2.1.2006", "02.01.06", "1/2/06", "1/2/2006"} {
			if !date.IsZero() {
				break
			}
			date, err = time.Parse(layout, cell)
			if err == nil {
				break
			}
		}
		if date.IsZero() {
			if serial, scanErr := strconv.ParseFloat(cell, 64); scanErr == nil && serial > 1000 {
				date, err = excelize.ExcelDateToTime(serial, false)
			}
		}
		if date.IsZero() || err != nil {
			return nil, fmt.Errorf("row %d: invalid date %q", i+1, cell)
		}
		w := Workshop{Date: date, Title: strings.TrimSpace(row[3])}
		if len(row) > 4 {
			w.Facilitator = strings.TrimSpace(row[4])
		}
		if len(row) > 6 {
			w.Room = strings.TrimSpace(row[6])
		}
		if w.Facilitator == "" || w.Room == "" {
			log.Printf("Skipping incomplete workshop on row %d", i+1)
			continue
		}
		w.Image = fmt.Sprintf("%s-%d-fb.jpg", date.Format("2006-01-02"), i+1)
		workshops = append(workshops, w)
	}
	sort.SliceStable(workshops, func(i, j int) bool { return workshops[i].Date.Before(workshops[j].Date) })
	if len(workshops) == 0 {
		return nil, fmt.Errorf("no complete workshops found in %q", sheetName)
	}
	return workshops, nil
}

func run() error {
	ctx := context.Background()
	key, err := os.ReadFile("../show-program/impro-neuf-management-99d59b5d3102.json")
	if err != nil {
		return err
	}
	config, err := google.JWTConfigFromJSON(key, drive.DriveReadonlyScope)
	if err != nil {
		return err
	}
	service, err := drive.NewService(ctx, option.WithHTTPClient(config.Client(ctx)))
	if err != nil {
		return err
	}
	response, err := service.Files.Export(sheetID, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet").Download()
	if err != nil {
		return err
	}
	defer response.Body.Close()
	workbook, err := excelize.OpenReader(response.Body)
	if err != nil {
		return err
	}
	defer workbook.Close()
	workshops, err := readWorkshops(workbook)
	if err != nil {
		return err
	}
	if err := os.MkdirAll("output", 0755); err != nil {
		return err
	}
	banner, err := template.ParseFiles("banner.tmpl")
	if err != nil {
		return err
	}
	index, err := template.ParseFiles("index.tmpl")
	if err != nil {
		return err
	}
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.NoSandbox, chromedp.DisableGPU)
	alloc, cancel := chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()
	browser, cancel := chromedp.NewContext(alloc)
	defer cancel()
	if err := chromedp.Run(browser); err != nil {
		return err
	}
	for _, workshop := range workshops {
		htmlPath := filepath.Join("output", strings.TrimSuffix(workshop.Image, ".jpg")+".html")
		file, err := os.Create(htmlPath)
		if err != nil {
			return err
		}
		err = banner.Execute(file, workshop)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		absolute, err := filepath.Abs(htmlPath)
		if err != nil {
			return err
		}
		var image []byte
		shotCtx, cancel := context.WithTimeout(browser, 30*time.Second)
		err = chromedp.Run(shotCtx, chromedp.EmulateViewport(1920, 1080), chromedp.Navigate("file:///"+filepath.ToSlash(absolute)), chromedp.Poll("window.layoutAdjusted === true", nil), chromedp.FullScreenshot(&image, 100))
		cancel()
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join("output", workshop.Image), image, 0644); err != nil {
			return err
		}
	}
	file, err := os.Create("output/index.html")
	if err != nil {
		return err
	}
	defer file.Close()
	return index.Execute(file, workshops)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
