package controllers

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"
)

// Signatures are embedded into the saved PDF so later template updates cannot
// change a finalized document.
func signatureImage(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	parts := strings.SplitN(value, ",", 2)
	if len(parts) != 2 || (parts[0] != "data:image/png;base64" && parts[0] != "data:image/jpeg;base64") || len(parts[1]) > 1400000 {
		return "", errors.New("Signature must be a PNG or JPEG image up to 1 MB")
	}
	data, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil || len(data) > 1024*1024 {
		return "", errors.New("Invalid signature image")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4000 || cfg.Height > 4000 {
		return "", errors.New("Signature dimensions must be at most 4000 by 4000")
	}
	if _, _, err = image.Decode(bytes.NewReader(data)); err != nil {
		return "", errors.New("Invalid signature image")
	}
	width := min(45.0, 20.0*float64(cfg.Width)/float64(cfg.Height))
	return fmt.Sprintf("<img src=%q style=\"width:%.2fmm\">", value, width), nil
}

func bodyWithSignatures(body, company, client string) string {
	companyImage, _ := signatureImage(company)
	clientImage, _ := signatureImage(client)
	if companyImage == "" {
		companyImage = "__________________"
	}
	if clientImage == "" {
		clientImage = "__________________"
	}
	return strings.NewReplacer("{{companySignature}}", companyImage, "{{clientSignature}}", clientImage).Replace(body)
}
