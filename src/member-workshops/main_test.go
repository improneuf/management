package main

import (
	"github.com/xuri/excelize/v2"
	"testing"
)

func TestReadWorkshops(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", sheetName)
	rows := [][]interface{}{
		{"Date", "To website", "To Peter", "Theme", "Facilitator", "Time", "Room"},
		{"2.4", false, false, "Later", "Miklós", "ignored", "Klubbscenen"},
		{46023, false, false, "Earlier", "Anne", "", "Room"},
		{"", true, true, "Undated note", "Anne", "", "Room"},
		{"3.4", true, true, "Incomplete", "Anne"},
	}
	for i, row := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow(sheetName, cell, &row); err != nil {
			t.Fatal(err)
		}
	}
	workshops, err := readWorkshops(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(workshops) != 2 || workshops[0].Title != "Earlier" || workshops[1].Facilitator != "Miklós" || workshops[1].Room != "Klubbscenen" {
		t.Fatalf("unexpected workshops: %+v", workshops)
	}
	if workshops[1].Date.Format("2006-01-02") != "2026-04-02" {
		t.Fatal(workshops[1].Date)
	}
	f.SetCellValue(sheetName, "A2", "bad date")
	if _, err := readWorkshops(f); err == nil {
		t.Fatal("invalid dates should fail")
	}
}
