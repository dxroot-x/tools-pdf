package service

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func MergePDFs(readers []io.ReadSeeker) ([]byte, error) {
	var buf bytes.Buffer
	conf := model.NewDefaultConfiguration()
	if err := api.MergeRaw(readers, &buf, false, conf); err != nil {
		return nil, fmt.Errorf("merge: %w", err)
	}
	return buf.Bytes(), nil
}

func SplitPDF(data []byte) ([]byte, error) {
	rs := bytes.NewReader(data)
	conf := model.NewDefaultConfiguration()
	ctx, err := api.ReadContext(rs, conf)
	if err != nil {
		return nil, fmt.Errorf("read PDF: %w", err)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := 1; i <= ctx.PageCount; i++ {
		pageReader, err := api.ExtractPage(ctx, i)
		if err != nil {
			continue
		}
		f, _ := zw.Create(fmt.Sprintf("page_%d.pdf", i))
		io.Copy(f, pageReader)
	}
	zw.Close()
	return buf.Bytes(), nil
}

func CompressPDF(data []byte) ([]byte, error) {
	rs := bytes.NewReader(data)
	var buf bytes.Buffer
	conf := model.NewDefaultConfiguration()
	if err := api.Optimize(rs, &buf, conf); err != nil {
		return nil, fmt.Errorf("compress: %w", err)
	}
	return buf.Bytes(), nil
}

func RotatePDF(data []byte, rotation int) ([]byte, error) {
	rs := bytes.NewReader(data)
	var buf bytes.Buffer
	conf := model.NewDefaultConfiguration()
	if err := api.Rotate(rs, &buf, rotation, nil, conf); err != nil {
		return nil, fmt.Errorf("rotate: %w", err)
	}
	return buf.Bytes(), nil
}

func ProtectPDF(data []byte, password string) ([]byte, error) {
	rs := bytes.NewReader(data)
	var buf bytes.Buffer
	conf := model.NewDefaultConfiguration()
	conf.UserPW = password
	conf.OwnerPW = password
	if err := api.Encrypt(rs, &buf, conf); err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}
	return buf.Bytes(), nil
}

func UnlockPDF(data []byte, password string) ([]byte, error) {
	rs := bytes.NewReader(data)
	var buf bytes.Buffer
	conf := model.NewDefaultConfiguration()
	conf.UserPW = password
	conf.OwnerPW = password
	if err := api.Decrypt(rs, &buf, conf); err != nil {
		if strings.Contains(err.Error(), "password") || strings.Contains(err.Error(), "auth") {
			return nil, fmt.Errorf("incorrect password or unsupported encryption")
		}
		return nil, fmt.Errorf("decrypt: %w", err)
	}
	return buf.Bytes(), nil
}
