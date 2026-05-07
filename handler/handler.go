package handler

import (
	"html/template"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/dxroot-x/tools-pdf/service"
)

var tmpl *template.Template

func init() {
	var err error
	tmpl, err = template.ParseGlob("template/*.html")
	if err != nil {
		log.Fatal("template parse:", err)
	}
	tmpl = template.Must(tmpl.ParseGlob("template/pages/*.html"))
	tmpl = template.Must(tmpl.ParseGlob("template/partials/*.html"))
}

func render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "template error", 500)
	}
}

func Home(w http.ResponseWriter, r *http.Request) {
	render(w, "home.html", nil)
}

func toolPage(w http.ResponseWriter, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["Page"] = name
	render(w, "tool.html", data)
}

func MergePage(w http.ResponseWriter, r *http.Request) {
	toolPage(w, "merge", map[string]any{
		"Title": "Merge PDFs", "Description": "Combine multiple PDF files into one document",
		"Endpoint": "/merge", "Accept": ".pdf", "Multiple": true,
	})
}
func Merge(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		render(w, "result-error.html", map[string]string{"Error": "File too large"})
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) < 2 {
		render(w, "result-error.html", map[string]string{"Error": "Upload at least 2 PDF files"})
		return
	}
	var readers []io.ReadSeeker
	for _, fh := range files {
		f, _ := fh.Open()
		data, _ := io.ReadAll(f)
		f.Close()
		readers = append(readers, strings.NewReader(string(data)))
	}
	result, err := service.MergePDFs(readers)
	if err != nil {
		render(w, "result-error.html", map[string]string{"Error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="merged.pdf"`)
	w.Write(result)
}

func SplitPage(w http.ResponseWriter, r *http.Request) {
	toolPage(w, "split", map[string]any{
		"Title": "Split PDF", "Description": "Split PDF into individual pages",
		"Endpoint": "/split", "Accept": ".pdf", "Multiple": false,
	})
}
func Split(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		render(w, "result-error.html", map[string]string{"Error": "File too large"})
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		render(w, "result-error.html", map[string]string{"Error": "No file uploaded"})
		return
	}
	f, _ := files[0].Open()
	data, _ := io.ReadAll(f)
	f.Close()
	zipData, err := service.SplitPDF(data)
	if err != nil {
		render(w, "result-error.html", map[string]string{"Error": err.Error()})
		return
	}
	name := strings.TrimSuffix(files[0].Filename, filepath.Ext(files[0].Filename)) + "_split.zip"
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(zipData)
}

func CompressPage(w http.ResponseWriter, r *http.Request) {
	toolPage(w, "compress", map[string]any{
		"Title": "Compress PDF", "Description": "Reduce PDF file size",
		"Endpoint": "/compress", "Accept": ".pdf", "Multiple": false,
	})
}
func Compress(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		render(w, "result-error.html", map[string]string{"Error": "File too large"})
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		render(w, "result-error.html", map[string]string{"Error": "No file uploaded"})
		return
	}
	f, _ := files[0].Open()
	data, _ := io.ReadAll(f)
	f.Close()
	result, err := service.CompressPDF(data)
	if err != nil {
		render(w, "result-error.html", map[string]string{"Error": err.Error()})
		return
	}
	name := strings.TrimSuffix(files[0].Filename, filepath.Ext(files[0].Filename)) + "_compressed.pdf"
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(result)
}

func RotatePage(w http.ResponseWriter, r *http.Request) {
	toolPage(w, "rotate", map[string]any{
		"Title": "Rotate PDF", "Description": "Rotate PDF pages",
		"Endpoint": "/rotate", "Accept": ".pdf", "Multiple": false,
	})
}
func Rotate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		render(w, "result-error.html", map[string]string{"Error": "File too large"})
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		render(w, "result-error.html", map[string]string{"Error": "No file uploaded"})
		return
	}
	f, _ := files[0].Open()
	data, _ := io.ReadAll(f)
	f.Close()
	rotation := 90
	if r.FormValue("rotation") == "180" {
		rotation = 180
	} else if r.FormValue("rotation") == "270" {
		rotation = 270
	}
	result, err := service.RotatePDF(data, rotation)
	if err != nil {
		render(w, "result-error.html", map[string]string{"Error": err.Error()})
		return
	}
	name := strings.TrimSuffix(files[0].Filename, filepath.Ext(files[0].Filename)) + "_rotated.pdf"
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(result)
}

func ProtectPage(w http.ResponseWriter, r *http.Request) {
	toolPage(w, "protect", map[string]any{
		"Title": "Protect PDF", "Description": "Add password protection",
		"Endpoint": "/protect", "Accept": ".pdf", "Multiple": false,
	})
}
func Protect(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		render(w, "result-error.html", map[string]string{"Error": "File too large"})
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		render(w, "result-error.html", map[string]string{"Error": "No file uploaded"})
		return
	}
	f, _ := files[0].Open()
	data, _ := io.ReadAll(f)
	f.Close()
	password := r.FormValue("password")
	if password == "" {
		render(w, "result-error.html", map[string]string{"Error": "Enter a password"})
		return
	}
	result, err := service.ProtectPDF(data, password)
	if err != nil {
		render(w, "result-error.html", map[string]string{"Error": err.Error()})
		return
	}
	name := strings.TrimSuffix(files[0].Filename, filepath.Ext(files[0].Filename)) + "_protected.pdf"
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(result)
}

func UnlockPage(w http.ResponseWriter, r *http.Request) {
	toolPage(w, "unlock", map[string]any{
		"Title": "Unlock PDF", "Description": "Remove password protection",
		"Endpoint": "/unlock", "Accept": ".pdf", "Multiple": false,
	})
}
func Unlock(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		render(w, "result-error.html", map[string]string{"Error": "File too large"})
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		render(w, "result-error.html", map[string]string{"Error": "No file uploaded"})
		return
	}
	f, _ := files[0].Open()
	data, _ := io.ReadAll(f)
	f.Close()
	password := r.FormValue("password")
	result, err := service.UnlockPDF(data, password)
	if err != nil {
		render(w, "result-error.html", map[string]string{"Error": err.Error()})
		return
	}
	name := strings.TrimSuffix(files[0].Filename, filepath.Ext(files[0].Filename)) + "_unlocked.pdf"
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(result)
}
