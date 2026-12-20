package models

import "errors"

var (
	ErrNotFound       = errors.New("документ не найден")
	ErrInvalidPDF     = errors.New("не удалось прочитать страницы PDF")
	ErrPageOutOfRange = errors.New("страница вне книги")
	ErrUnavailable    = errors.New("данные временно недоступны")
)

type DocumentStatus struct {
	Status     string
	PagesReady int32
	PagesTotal int32
	Error      string
}

type PageRange struct {
	ID    string
	First int32
	Last  int32
}

type Page struct {
	Number    int32
	Source    string
	RawText   string
	CleanText string
	Cleaned   bool
}
