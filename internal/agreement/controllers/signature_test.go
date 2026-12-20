package controllers

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/go-pdf/fpdf"
	xhtml "golang.org/x/net/html"
)

func TestSignatureImages(t *testing.T) {
	imgA := image.NewRGBA(image.Rect(0, 0, 180, 60))
	imgA.Set(0, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	imgB := image.NewRGBA(image.Rect(0, 0, 180, 60))
	imgB.Set(0, 0, color.RGBA{R: 200, G: 100, B: 50, A: 255})
	var dataA, dataB bytes.Buffer
	if err := png.Encode(&dataA, imgA); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&dataB, imgB); err != nil {
		t.Fatal(err)
	}
	sigA := "data:image/png;base64," + base64.StdEncoding.EncodeToString(dataA.Bytes())
	sigB := "data:image/png;base64," + base64.StdEncoding.EncodeToString(dataB.Bytes())
	markup, err := signatureImage(sigA)
	if err != nil || !strings.Contains(markup, "45.00mm") {
		t.Fatalf("signature: %s %v", markup, err)
	}
	body := bodyWithSignatures("<table><tr><th>FIRST PARTY</th><th>SECOND PARTY</th></tr><tr><td>{{companySignature}}</td><td>{{clientSignature}}</td></tr></table>", sigA, sigB)
	if strings.Count(body, "<img") != 2 {
		t.Fatal("both signatures must render")
	}
	if _, err := buildAgreementPDFBytes("", body, "", CreateAgreementRequest{}, ""); err != nil {
		t.Fatal(err)
	}
	pdf := fpdf.New("P", "mm", "A4", "")
	keyA, _, okA := registerInlineDataImage(pdf, sigA)
	keyB, _, okB := registerInlineDataImage(pdf, sigB)
	if !okA || !okB || keyA == keyB {
		t.Fatalf("expected distinct image keys for distinct signatures, got %q and %q", keyA, keyB)
	}
	doc, err := xhtml.Parse(strings.NewReader(markup))
	if err != nil {
		t.Fatal(err)
	}
	var findImg func(*xhtml.Node) *xhtml.Node
	findImg = func(n *xhtml.Node) *xhtml.Node {
		if n.Type == xhtml.ElementNode && n.Data == "img" {
			return n
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if found := findImg(c); found != nil {
				return found
			}
		}
		return nil
	}
	imgNode := findImg(doc)
	if imgNode == nil {
		t.Fatal("missing img node")
	}
	h, ok := measureHTMLImageHeight(pdf, imgNode, 80)
	if !ok || h <= 0 {
		t.Fatalf("expected positive measured height for base64 image, got h=%v ok=%v", h, ok)
	}
	if _, err := signatureImage("data:image/png;base64,invalid"); err == nil {
		t.Fatal("invalid image accepted")
	}
}
