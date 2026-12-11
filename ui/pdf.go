package ui

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"github.com/go-pdf/fpdf"
	"salary_app/models"
)

// exportEmployeesToPDF открывает окно сохранения и создаёт PDF-отчёт по списку сотрудников
func exportEmployeesToPDF(employees []models.Employee, title string, w fyne.Window) {
	if len(employees) == 0 {
		showError("Нет данных для печати в PDF", w)
		return
	}

	dlg := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			showError("Ошибка выбора файла: "+err.Error(), w)
			return
		}
		if writer == nil {
			return
		}
		defer writer.Close()

		pdf := buildEmployeesPDF(employees, title)
		if err := pdf.Output(writer); err != nil {
			showError("Ошибка создания PDF: "+err.Error(), w)
			return
		}
		showInfo("PDF-документ успешно сохранён", w)
	}, w)
	dlg.SetFileName("salary_report.pdf")
	dlg.SetFilter(storage.NewExtensionFileFilter([]string{".pdf"}))
	dlg.Show()
}

// buildEmployeesPDF формирует PDF-документ с таблицей зарплат
func buildEmployeesPDF(employees []models.Employee, title string) *fpdf.Fpdf {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.AddPage()

	// Используем встроенный в Fyne шрифт с поддержкой русского языка
	pdf.AddUTF8FontFromBytes("NotoSans", "", theme.DefaultTextFont().Content())
	pdf.AddUTF8FontFromBytes("NotoSans", "B", theme.DefaultTextBoldFont().Content())

	// Заголовок документа
	pdf.SetFont("NotoSans", "B", 16)
	pdf.CellFormat(0, 10, title, "", 1, "C", false, 0, "")
	pdf.Ln(4)

	// Заголовки и ширина колонок (сумма ~ 277 мм для альбомного A4)
	headers := []string{"ID", "Ф.И.О.", "Таб. №", "Год", "Месяц", "Часы", "Тариф", "Брутто", "Налог", "Нетто"}
	widths := []float64{12, 70, 22, 16, 27, 20, 25, 28, 27, 30}

	pdf.SetFont("NotoSans", "B", 10)
	pdf.SetFillColor(232, 240, 254)
	for i, h := range headers {
		pdf.CellFormat(widths[i], 8, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Строки таблицы
	pdf.SetFont("NotoSans", "", 10)
	var totalNet float64
	for _, e := range employees {
		net := e.NetSalary()
		totalNet += net

		row := []string{
			strconv.Itoa(e.ID),
			e.FullName,
			e.TabNumber,
			strconv.Itoa(e.Year),
			models.MonthName(e.Month),
			fmt.Sprintf("%.1f", e.HoursWorked),
			fmt.Sprintf("%.2f", e.HourlyRate),
			fmt.Sprintf("%.2f", e.GrossSalary()),
			fmt.Sprintf("%.2f", e.Tax()),
			fmt.Sprintf("%.2f", net),
		}
		for i, val := range row {
			align := "R"
			if i == 0 || i == 2 || i == 3 {
				align = "C"
			} else if i == 1 || i == 4 {
				align = "L"
			}
			pdf.CellFormat(widths[i], 7, val, "1", 0, align, false, 0, "")
		}
		pdf.Ln(-1)
	}

	// Итоговая строка
	pdf.Ln(4)
	pdf.SetFont("NotoSans", "B", 12)
	pdf.CellFormat(0, 8, fmt.Sprintf("Итого к выплате (нетто): %.2f руб.", totalNet), "", 1, "R", false, 0, "")

	return pdf
}
