package pdf

import (
	"fmt"
	"io"

	"github.com/signintech/gopdf"
)

type Pdf interface {
	AddText(text string) error
	AddTextAt(text string, x, y float64) error
	AddPage() error
	SetFont(size int) error
	WriteTo(w io.Writer) (int64, error)
}

type Config struct {
	FontPath string
	FontSize int
	PageSize *gopdf.Rect
}

type pdf struct {
	doc        *gopdf.GoPdf
	fontPath   string
	fontSize   int
	xPos       float64
	yPos       float64
	lineHeight float64
}

func NewPdf(config Config) (Pdf, error) {
	doc := &gopdf.GoPdf{}

	pageSize := config.PageSize
	if pageSize == nil {
		pageSize = gopdf.PageSizeA4
	}

	doc.Start(gopdf.Config{PageSize: *pageSize})

	if config.FontPath == "" {
		return nil, fmt.Errorf("font path is required")
	}

	err := doc.AddTTFFont("main", config.FontPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load font: %w", err)
	}

	fontSize := config.FontSize
	if fontSize == 0 {
		fontSize = 12
	}

	err = doc.SetFont("main", "", fontSize)
	if err != nil {
		return nil, fmt.Errorf("failed to set font: %w", err)
	}

	return &pdf{
		doc:        doc,
		fontPath:   config.FontPath,
		fontSize:   fontSize,
		xPos:       50.0,
		yPos:       50.0,
		lineHeight: 15.0,
	}, nil
}

func (p *pdf) AddText(text string) error {
	p.doc.SetXY(p.xPos, p.yPos)
	p.yPos += p.lineHeight
	return p.doc.Cell(nil, text)
}

func (p *pdf) AddTextAt(text string, x, y float64) error {
	p.doc.SetX(x)
	p.doc.SetY(y)
	return p.doc.Text(text)
}

func (p *pdf) AddPage() error {
	p.doc.AddPage()
	return nil
}

func (p *pdf) SetFont(size int) error {
	if size <= 0 {
		return fmt.Errorf("font size must be positive")
	}
	p.fontSize = size
	return p.doc.SetFont("main", "", size)
}

func (p *pdf) WriteTo(w io.Writer) (int64, error) {
	return p.doc.WriteTo(w)
}
