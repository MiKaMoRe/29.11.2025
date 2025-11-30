package response

import (
	"fmt"
	"net/http"

	"workmate/m/pkg/pdf"
)

func PDF(w http.ResponseWriter, pdf pdf.Pdf) error {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=document.pdf")
	w.WriteHeader(http.StatusOK)

	_, err := pdf.WriteTo(w)
	if err != nil {
		return fmt.Errorf("can't write pdf: %v", err)
	}

	return nil
}
