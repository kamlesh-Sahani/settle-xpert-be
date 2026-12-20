package controllers

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"lead-crm/backend/assets"
	"lead-crm/backend/database"
	"lead-crm/backend/internal/agreement/models"
	leadmodels "lead-crm/backend/internal/lead/models"
	"lead-crm/backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-pdf/fpdf"
	"github.com/kamlesh-Sahani/go-commons/response"
	commonsutils "github.com/kamlesh-Sahani/go-commons/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	xhtml "golang.org/x/net/html"
)

const (
	pageMarginL          = 15.0
	pageMarginR          = 15.0
	pageMarginT          = 15.0
	pageContentW         = 210.0 - pageMarginL - pageMarginR // 180mm
	pageBottomWithFooter = 277.0
	pageBottomNoFooter   = 282.0
	maxFeeScheduleMonths = 120
)

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

type rgbColor struct {
	r, g, b int
}

var (
	colorBlack      = rgbColor{0, 0, 0}
	colorSlate950   = rgbColor{2, 6, 23}
	colorSlate900   = rgbColor{15, 23, 42}
	colorSlate800   = rgbColor{30, 41, 59}
	colorSlate600   = rgbColor{71, 85, 105}
	colorSlate500   = rgbColor{100, 116, 139}
	colorSlate400   = rgbColor{148, 163, 184}
	colorGreenHdr   = rgbColor{53, 122, 87}
	colorNavyHdr    = rgbColor{27, 54, 93}
	colorWhite      = rgbColor{255, 255, 255}
	colorGreen700   = rgbColor{21, 128, 61}
	colorEmerald700 = rgbColor{4, 120, 87}
	colorEmerald800 = rgbColor{6, 95, 70}
	colorBorder     = rgbColor{203, 213, 225}
	colorRowTint    = rgbColor{248, 250, 252}
	colorSlateHdr   = rgbColor{241, 245, 249}
)

type textSegment struct {
	text      string
	bold      bool
	italic    bool
	underline bool
	strike    bool
	mono      bool
	fontSize  float64
	color     *rgbColor
}

type pdfFontConfig struct {
	family  string
	unicode bool
}

type GenerateAgreementPDFRequest struct {
	LeadID string `json:"leadId" binding:"required,max=64"`
}

func resolveAssetPath(rel string) string {
	candidates := []string{
		filepath.Join("assets", rel),
		filepath.Join("backend", "assets", rel),
		filepath.Join("..", "assets", rel),
		filepath.Join("..", "..", "assets", rel),
		filepath.Join("..", "..", "..", "assets", rel),
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func configurePDFFonts(pdf *fpdf.Fpdf) pdfFontConfig {
	regular := resolveAssetPath(filepath.Join("fonts", "Inter-Regular.ttf"))
	bold := resolveAssetPath(filepath.Join("fonts", "Inter-Bold.ttf"))
	italic := resolveAssetPath(filepath.Join("fonts", "Inter-Italic.ttf"))
	boldItalic := resolveAssetPath(filepath.Join("fonts", "Inter-BoldItalic.ttf"))

	if regular != "" && bold != "" {
		if italic == "" {
			italic = regular
		}
		if boldItalic == "" {
			boldItalic = bold
		}
		pdf.AddUTF8Font("Inter", "", regular)
		pdf.AddUTF8Font("Inter", "B", bold)
		pdf.AddUTF8Font("Inter", "I", italic)
		pdf.AddUTF8Font("Inter", "BI", boldItalic)
		if pdf.Ok() {
			return pdfFontConfig{family: "Inter", unicode: true}
		}
		pdf.ClearError()
	}

	// Fallback to embedded fonts so production binaries work regardless of CWD
	regBytes, errReg := assets.Files.ReadFile("fonts/Inter-Regular.ttf")
	boldBytes, errBold := assets.Files.ReadFile("fonts/Inter-Bold.ttf")
	if errReg == nil && errBold == nil {
		italicBytes, errItalic := assets.Files.ReadFile("fonts/Inter-Italic.ttf")
		if errItalic != nil {
			italicBytes = regBytes
		}
		boldItalicBytes, errBI := assets.Files.ReadFile("fonts/Inter-BoldItalic.ttf")
		if errBI != nil {
			boldItalicBytes = boldBytes
		}
		pdf.AddUTF8FontFromBytes("Inter", "", regBytes)
		pdf.AddUTF8FontFromBytes("Inter", "B", boldBytes)
		pdf.AddUTF8FontFromBytes("Inter", "I", italicBytes)
		pdf.AddUTF8FontFromBytes("Inter", "BI", boldItalicBytes)
		if pdf.Ok() {
			return pdfFontConfig{family: "Inter", unicode: true}
		}
		pdf.ClearError()
	}

	return pdfFontConfig{family: "Helvetica", unicode: false}
}

func cleanText(cfg pdfFontConfig, s string) string {
	if cfg.unicode {
		return s
	}
	return sanitizeForLatin1PDF(s)
}

func stripHTMLTags(s string) string {
	return htmlTagRe.ReplaceAllString(s, " ")
}

// GeneratePDF renders the agreement PDF for a lead using saved lead data and DB agreement templates.
func GeneratePDF(c *gin.Context) {
	var rawReq GenerateAgreementPDFRequest
	if err := c.ShouldBindJSON(&rawReq); err != nil {
		response.BadRequest(c, commonsutils.FormatValidationError(err))
		return
	}

	leadObjID, err := primitive.ObjectIDFromHex(strings.TrimSpace(rawReq.LeadID))
	if err != nil || leadObjID.IsZero() {
		response.BadRequest(c, "Invalid lead ID format")
		return
	}

	leadCol := database.GetCollection("leads")
	tplCol := database.GetCollection(models.AgreementTemplateCollection)
	if leadCol == nil || tplCol == nil {
		response.InternalServerError(c, "Database service unavailable")
		return
	}

	ctx := c.Request.Context()
	var existing leadmodels.Lead
	if err := leadCol.FindOne(
		ctx,
		bson.M{"_id": leadObjID, "deleted_at": bson.M{"$exists": false}},
	).Decode(&existing); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			response.NotFound(c, "Lead not found")
			return
		}
		log.Printf("[ERROR] [AgreementPDF] FindOne lead failed: %v", err)
		response.InternalServerError(c, "Failed to retrieve lead")
		return
	}

	if existing.Agreement == nil {
		response.BadRequest(c, "Agreement details not found for this lead. Please save the agreement first.")
		return
	}

	var tpl models.AgreementTemplate
	if err := tplCol.FindOne(
		ctx,
		bson.M{"key": models.DefaultAgreementTemplateKey},
	).Decode(&tpl); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			response.BadRequest(c, "Agreement template not found. Please save a template first.")
			return
		}
		log.Printf("[ERROR] [AgreementPDF] FindOne template failed: %v", err)
		response.InternalServerError(c, "Failed to retrieve agreement template")
		return
	}
	if strings.TrimSpace(stripHTMLTags(tpl.Body)) == "" {
		response.BadRequest(c, "Agreement body template cannot be empty")
		return
	}

	var lenders []leadmodels.Lender
	var monthlyIncome float64
	if existing.Financial != nil {
		lenders = existing.Financial.Lenders
		monthlyIncome = existing.Financial.MonthlyIncome
	}

	agreementDetails := AgreementDetailsInput{
		Duration:           existing.Agreement.Duration,
		ResolutionDuration: existing.Agreement.ResolutionDuration,
		ConsultingFees:     existing.Agreement.ConsultingFees,
		StartDate:          existing.Agreement.StartDate,
		ExecutedDate:       existing.Agreement.ExecutedDate,
		MonthlyIncome:      monthlyIncome,
	}
	preparedBy := strings.TrimSpace(existing.Agreement.PreparedByName)
	if preparedBy == "" {
		if emp, ok := utils.GetAuthEmployee(c); ok && emp != nil {
			preparedBy = strings.TrimSpace(emp.Name)
		}
	}

	now := time.Now().Local()
	if agreementDetails.ExecutedDate == nil || agreementDetails.ExecutedDate.IsZero() {
		agreementDetails.ExecutedDate = &now
	}
	if agreementDetails.StartDate == nil || agreementDetails.StartDate.IsZero() {
		agreementDetails.StartDate = agreementDetails.ExecutedDate
	}

	req := CreateAgreementRequest{
		ClientSignature: existing.Agreement.ClientSignature,
		LeadID:          leadObjID.Hex(),
		Lenders:         lenders,
		Personal: AgreementPersonalInput{
			FullName:    existing.Personal.FullName,
			PANNumber:   existing.Personal.PANNumber,
			DOB:         existing.Personal.DOB,
			Phone:       existing.Personal.Phone,
			Email:       existing.Personal.Email,
			FullAddress: existing.Personal.FullAddress,
		},
		Agreement: agreementDetails,
	}

	buf, err := buildAgreementPDFBytes(tpl.Header, bodyWithSignatures(tpl.Body, tpl.Signature, req.ClientSignature), tpl.Footer, req, preparedBy)
	if err != nil {
		log.Printf("[ERROR] [AgreementPDF] PDF render failed: %v", err)
		response.InternalServerError(c, "Failed to generate PDF")
		return
	}

	filename := "Agreement.pdf"
	if safeNum := sanitizeFilenamePart(existing.LeadNumber); safeNum != "" {
		filename = fmt.Sprintf("Agreement_%s.pdf", safeNum)
	}

	c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	c.Data(http.StatusOK, "application/pdf", buf)
}

func sanitizeFilenamePart(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func buildAgreementPDFBytes(templateHeader, templateBody, templateFooter string, req CreateAgreementRequest, preparedBy string) ([]byte, error) {
	replacements := buildPlaceholderReplacements(req, preparedBy)
	hasHeader := strings.TrimSpace(stripHTMLTags(templateHeader)) != ""
	hasFooter := strings.TrimSpace(stripHTMLTags(templateFooter)) != ""

	bottomY := pageBottomNoFooter
	if hasFooter {
		bottomY = pageBottomWithFooter
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	fontCfg := configurePDFFonts(pdf)
	pdf.SetMargins(pageMarginL, pageMarginT, pageMarginR)
	pdf.SetAutoPageBreak(true, 297.0-bottomY)
	pdf.AliasNbPages("")

	pdf.SetHeaderFunc(func() {
		if hasHeader {
			renderPDFHeader(pdf, fontCfg, templateHeader, replacements)
		}
	})
	pdf.SetFooterFunc(func() {
		if hasFooter {
			renderPDFFooter(pdf, fontCfg, templateFooter, replacements)
		}
	})

	pdf.AddPage()
	renderHTMLAgreementBody(pdf, fontCfg, templateBody, replacements, req, bottomY)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type htmlRenderConfig struct {
	fontCfg          pdfFontConfig
	replacer         *strings.Replacer
	defaultAlign     string
	defaultColor     rgbColor
	headingColor     rgbColor
	bodySize         float64
	bodyLineH        float64
	hSizes           [6]float64
	hLineHs          [6]float64
	blockGap         float64
	headingTopGap    float64
	headingBottomGap float64
	allowPageBreak   bool
	maxY             float64
	enableBlocks     bool
	req              CreateAgreementRequest
}

func renderPDFHeader(pdf *fpdf.Fpdf, fontCfg pdfFontConfig, templateHeader string, replacements map[string]string) {
	pdf.SetXY(pageMarginL, 10.0)
	cfg := htmlRenderConfig{
		fontCfg:          fontCfg,
		replacer:         buildPlaceholderReplacer(replacements, pdf.PageNo()),
		defaultAlign:     "L",
		defaultColor:     colorSlate800,
		headingColor:     colorSlate900,
		bodySize:         9.5,
		bodyLineH:        4.6,
		hSizes:           [6]float64{13.0, 11.5, 10.5, 10.0, 9.5, 9.0},
		hLineHs:          [6]float64{6.0, 5.4, 5.0, 4.8, 4.6, 4.4},
		blockGap:         1.0,
		headingTopGap:    0.5,
		headingBottomGap: 0.8,
		allowPageBreak:   false,
		maxY:             75.0,
		enableBlocks:     false,
	}
	renderHTMLContent(pdf, cfg, templateHeader)

	nextY := pdf.GetY() + 4.5
	if nextY < 29.0 {
		nextY = 29.0
	}
	pdf.SetXY(pageMarginL, nextY)
}

func renderPDFFooter(pdf *fpdf.Fpdf, fontCfg pdfFontConfig, templateFooter string, replacements map[string]string) {
	pdf.SetXY(pageMarginL, 281.5)
	cfg := htmlRenderConfig{
		fontCfg:          fontCfg,
		replacer:         buildPlaceholderReplacer(replacements, pdf.PageNo()),
		defaultAlign:     "C",
		defaultColor:     colorSlate500,
		headingColor:     colorSlate600,
		bodySize:         9.0,
		bodyLineH:        4.4,
		hSizes:           [6]float64{11.5, 10.5, 9.8, 9.2, 9.0, 8.8},
		hLineHs:          [6]float64{5.2, 4.8, 4.6, 4.4, 4.4, 4.2},
		blockGap:         0.6,
		headingTopGap:    0.4,
		headingBottomGap: 0.6,
		allowPageBreak:   false,
		maxY:             294.5,
		enableBlocks:     false,
	}
	renderHTMLContent(pdf, cfg, templateFooter)
}

func renderHTMLAgreementBody(pdf *fpdf.Fpdf, fontCfg pdfFontConfig, htmlBody string, replacements map[string]string, req CreateAgreementRequest, bottomY float64) {
	cfg := htmlRenderConfig{
		fontCfg:          fontCfg,
		replacer:         buildPlaceholderReplacer(replacements, 0),
		defaultAlign:     "L",
		defaultColor:     colorSlate950,
		headingColor:     colorSlate950,
		bodySize:         10.5,
		bodyLineH:        5.5,
		hSizes:           [6]float64{14.0, 11.8, 10.8, 10.4, 10.0, 9.5},
		hLineHs:          [6]float64{6.4, 5.8, 5.4, 5.2, 5.0, 4.8},
		blockGap:         1.4,
		headingTopGap:    2.2,
		headingBottomGap: 1.2,
		allowPageBreak:   true,
		maxY:             bottomY,
		enableBlocks:     true,
		req:              req,
	}
	renderHTMLContent(pdf, cfg, htmlBody)
}

func parseWrappedHTML(raw string) *xhtml.Node {
	doc, err := xhtml.Parse(strings.NewReader("<div>" + raw + "</div>"))
	if err != nil {
		return nil
	}
	var root *xhtml.Node
	var findRoot func(*xhtml.Node)
	findRoot = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode && n.Data == "div" {
			root = n
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findRoot(c)
			if root != nil {
				return
			}
		}
	}
	findRoot(doc)
	return root
}

func extractNodeAlign(n *xhtml.Node, fallback string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, "align") {
			switch strings.ToLower(strings.TrimSpace(a.Val)) {
			case "center":
				return "C"
			case "right":
				return "R"
			case "justify":
				return "J"
			case "left":
				return "L"
			}
		}
		if strings.EqualFold(a.Key, "style") {
			low := strings.ToLower(a.Val)
			if strings.Contains(low, "text-align") {
				if strings.Contains(low, "center") {
					return "C"
				}
				if strings.Contains(low, "right") {
					return "R"
				}
				if strings.Contains(low, "justify") {
					return "J"
				}
				if strings.Contains(low, "left") {
					return "L"
				}
			}
		}
	}
	return fallback
}

func buildPlaceholderReplacer(replacements map[string]string, pageNo int) *strings.Replacer {
	extra := 0
	if pageNo > 0 {
		extra = 4
	}
	pairs := make([]string, 0, len(replacements)*2+extra)
	if pageNo > 0 {
		pairs = append(pairs, "{{page}}", strconv.Itoa(pageNo), "{{totalPages}}", "{nb}")
	}
	for token, val := range replacements {
		pairs = append(pairs, token, val)
	}
	return strings.NewReplacer(pairs...)
}

func applyPlaceholders(cfg pdfFontConfig, replacer *strings.Replacer, text string) string {
	if replacer != nil {
		text = replacer.Replace(text)
	}
	return cleanText(cfg, text)
}

func collectInlineHTML(cfg pdfFontConfig, replacer *strings.Replacer, n *xhtml.Node, b, it, u, s, mono bool, fontSize float64, defaultColor *rgbColor, out *[]textSegment) {
	switch n.Type {
	case xhtml.TextNode:
		if n.Data == "" {
			return
		}
		*out = append(*out, textSegment{
			text:      applyPlaceholders(cfg, replacer, n.Data),
			bold:      b,
			italic:    it,
			underline: u,
			strike:    s,
			mono:      mono,
			fontSize:  fontSize,
			color:     defaultColor,
		})
	case xhtml.ElementNode:
		nb, nit, nu, ns, nmono := b, it, u, s, mono
		nFontSize := fontSize
		nColor := defaultColor
		styles := parseStyleAttr(n)
		if c, ok := parseCSSColor(styles["color"]); ok {
			nColor = &c
		}
		if sz, ok := parseCSSFontSizePt(styles["font-size"]); ok {
			nFontSize = sz
		}
		if ff, ok := styles["font-family"]; ok && strings.Contains(strings.ToLower(ff), "monospace") {
			nmono = true
		}
		if fw, ok := styles["font-weight"]; ok {
			lowFW := strings.ToLower(fw)
			if lowFW == "bold" || lowFW == "600" || lowFW == "700" || lowFW == "800" {
				nb = true
			} else if lowFW == "normal" || lowFW == "400" {
				nb = false
			}
		}
		if td, ok := styles["text-decoration"]; ok {
			lowTD := strings.ToLower(td)
			if strings.Contains(lowTD, "underline") {
				nu = true
			}
			if strings.Contains(lowTD, "line-through") {
				ns = true
			}
		}

		switch strings.ToLower(n.Data) {
		case "strong", "b":
			nb = true
		case "em", "i":
			nit = true
		case "u":
			nu = true
		case "s", "del", "strike":
			ns = true
		case "code", "kbd", "samp":
			nmono = true
		case "span":
			for _, a := range n.Attr {
				if strings.EqualFold(a.Key, "class") && strings.Contains(strings.ToLower(a.Val), "mono") {
					nmono = true
				}
			}
		case "br":
			*out = append(*out, textSegment{text: "\n"})
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			collectInlineHTML(cfg, replacer, c, nb, nit, nu, ns, nmono, nFontSize, nColor, out)
		}
	}
}

func parseStyleAttr(n *xhtml.Node) map[string]string {
	out := map[string]string{}
	if n == nil {
		return out
	}
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, "style") {
			for _, decl := range strings.Split(a.Val, ";") {
				parts := strings.SplitN(decl, ":", 2)
				if len(parts) != 2 {
					continue
				}
				k := strings.ToLower(strings.TrimSpace(parts[0]))
				v := strings.TrimSpace(parts[1])
				if k != "" && v != "" {
					out[k] = v
				}
			}
		}
	}
	return out
}

func getAttr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func parseCSSColor(raw string) (rgbColor, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return rgbColor{}, false
	}
	switch s {
	case "black":
		return colorBlack, true
	case "white":
		return rgbColor{255, 255, 255}, true
	}
	if strings.HasPrefix(s, "#") {
		hex := s[1:]
		if len(hex) == 3 {
			hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
		}
		if len(hex) == 6 {
			r, err1 := strconv.ParseInt(hex[0:2], 16, 64)
			g, err2 := strconv.ParseInt(hex[2:4], 16, 64)
			b, err3 := strconv.ParseInt(hex[4:6], 16, 64)
			if err1 == nil && err2 == nil && err3 == nil {
				return rgbColor{int(r), int(g), int(b)}, true
			}
		}
	}
	return rgbColor{}, false
}

func parseCSSFontSizePt(raw string) (float64, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasSuffix(s, "pt") {
		if v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "pt")), 64); err == nil && v > 0 {
			return v, true
		}
	}
	if strings.HasSuffix(s, "px") {
		if v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "px")), 64); err == nil && v > 0 {
			return v * 0.75, true
		}
	}
	return 0, false
}

func parseCSSLengthMM(raw string, parentMM float64) (float64, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return 0, false
	}
	if strings.HasSuffix(s, "%") {
		if v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "%")), 64); err == nil && v > 0 && parentMM > 0 {
			return parentMM * (v / 100.0), true
		}
	}
	if strings.HasSuffix(s, "mm") {
		if v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "mm")), 64); err == nil && v > 0 {
			return v, true
		}
	}
	if strings.HasSuffix(s, "px") {
		if v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "px")), 64); err == nil && v > 0 {
			return v * 0.264583, true
		}
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil && v > 0 {
		return v * 0.264583, true
	}
	return 0, false
}

func parseBorderShorthand(raw string) (widthMM float64, color rgbColor, ok bool) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.EqualFold(s, "none") || s == "0" {
		return 0, rgbColor{}, false
	}
	widthMM = 0.35
	color = colorBorder
	for _, tok := range strings.Fields(s) {
		low := strings.ToLower(tok)
		if strings.HasSuffix(low, "px") {
			if px, err := strconv.ParseFloat(strings.TrimSuffix(low, "px"), 64); err == nil && px > 0 {
				widthMM = math.Max(px*0.264583, 0.2)
			}
		} else if c, cOK := parseCSSColor(tok); cOK {
			color = c
		}
	}
	return widthMM, color, true
}

func registerInlineDataImage(pdf *fpdf.Fpdf, src string) (imgKey, imgType string, ok bool) {
	commaIdx := strings.Index(src, ",")
	if commaIdx == -1 {
		return "", "", false
	}
	meta := strings.ToLower(src[:commaIdx])
	payload := src[commaIdx+1:]
	rawBytes, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", "", false
	}
	imgType = "PNG"
	if strings.Contains(meta, "jpeg") || strings.Contains(meta, "jpg") {
		imgType = "JPG"
	}
	sum := sha256.Sum256(rawBytes)
	imgKey = fmt.Sprintf("inline-%x", sum[:16])
	if pdf.GetImageInfo(imgKey) == nil {
		pdf.RegisterImageOptionsReader(imgKey, fpdf.ImageOptions{ImageType: imgType}, bytes.NewReader(rawBytes))
		if !pdf.Ok() {
			pdf.ClearError()
			return "", "", false
		}
	}
	return imgKey, imgType, true
}

func renderHTMLImage(pdf *fpdf.Fpdf, imgNode *xhtml.Node, x, y, maxW float64) (float64, bool) {
	src := getAttr(imgNode, "src")
	if src == "" {
		return 0, false
	}

	styles := parseStyleAttr(imgNode)
	targetW := 35.0
	if wStr := styles["width"]; wStr != "" {
		if w, ok := parseCSSLengthMM(wStr, maxW); ok {
			targetW = w
		}
	} else if wAttr := getAttr(imgNode, "width"); wAttr != "" {
		if w, ok := parseCSSLengthMM(wAttr, maxW); ok {
			targetW = w
		}
	}
	if maxW > 0 && targetW > maxW {
		targetW = maxW
	}

	var imgKey, imgType string
	if strings.HasPrefix(src, "data:image/") {
		var ok bool
		imgKey, imgType, ok = registerInlineDataImage(pdf, src)
		if !ok {
			return 0, false
		}
	} else {
		cleanSrc := strings.TrimPrefix(src, "/")
		if cleanSrc == "logo.png" || strings.HasSuffix(cleanSrc, "settlexpert-logo.png") {
			cleanSrc = "settlexpert-logo.png"
		}
		imgType = "PNG"
		if strings.HasSuffix(strings.ToLower(cleanSrc), ".jpg") || strings.HasSuffix(strings.ToLower(cleanSrc), ".jpeg") {
			imgType = "JPG"
		}
		if diskPath := resolveAssetPath(cleanSrc); diskPath != "" {
			imgKey = diskPath
		} else if assetBytes, err := assets.Files.ReadFile(cleanSrc); err == nil {
			imgKey = cleanSrc
			if pdf.GetImageInfo(imgKey) == nil {
				pdf.RegisterImageOptionsReader(imgKey, fpdf.ImageOptions{ImageType: imgType}, bytes.NewReader(assetBytes))
				if !pdf.Ok() {
					pdf.ClearError()
					return 0, false
				}
			}
		} else {
			return 0, false
		}
	}

	pdf.ImageOptions(imgKey, x, y, targetW, 0, false, fpdf.ImageOptions{ImageType: imgType}, 0, "")
	if !pdf.Ok() {
		pdf.ClearError()
		return 0, false
	}
	info := pdf.GetImageInfo(imgKey)
	if info != nil && info.Width() > 0 {
		return targetW * (info.Height() / info.Width()), true
	}
	return 12.0, true
}

func extractRawText(n *xhtml.Node) string {
	var sb strings.Builder
	var walk func(*xhtml.Node)
	walk = func(node *xhtml.Node) {
		if node.Type == xhtml.TextNode {
			sb.WriteString(node.Data)
		}
		for ch := node.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	walk(n)
	return sb.String()
}

func plainFromSegs(segs []textSegment) string {
	var sb strings.Builder
	for _, s := range segs {
		sb.WriteString(s.text)
	}
	return strings.TrimSpace(sb.String())
}

func isBlockElementTag(tag string) bool {
	switch tag {
	case "h1", "h2", "h3", "h4", "h5", "h6",
		"p", "hr", "ul", "ol", "li", "blockquote",
		"div", "section", "article", "header", "footer",
		"table", "thead", "tbody", "tfoot", "tr":
		return true
	default:
		return false
	}
}

func headingLevel(tag string) (int, bool) {
	switch tag {
	case "h1":
		return 0, true
	case "h2":
		return 1, true
	case "h3":
		return 2, true
	case "h4":
		return 3, true
	case "h5":
		return 4, true
	case "h6":
		return 5, true
	default:
		return 0, false
	}
}

func isBlockElementTagWithImg(tag string) bool {
	return isBlockElementTag(tag) || tag == "img"
}

func renderHTMLContent(pdf *fpdf.Fpdf, cfg htmlRenderConfig, rawHTML string) {
	root := parseWrappedHTML(rawHTML)
	if root == nil {
		txt := applyPlaceholders(cfg.fontCfg, cfg.replacer, strings.TrimSpace(stripHTMLTags(rawHTML)))
		if txt == "" {
			return
		}
		renderRichWrappedTextAligned(pdf, cfg.fontCfg, pageMarginL, pageContentW, cfg.bodyLineH, cfg.bodySize, cfg.defaultAlign, cfg.allowPageBreak, cfg.maxY, []textSegment{
			{text: txt, color: &cfg.defaultColor},
		})
		return
	}

	handleSpecialBlockToken := func(raw string) bool {
		if !cfg.enableBlocks {
			return false
		}
		switch strings.TrimSpace(raw) {
		case "{{pageBreak}}":
			if cfg.allowPageBreak {
				pdf.AddPage()
			}
			return true
		case "{{signatureBlock}}":
			renderSignatureBlock(pdf, cfg.fontCfg, cfg.req.Personal.FullName, cfg.maxY, cfg.allowPageBreak)
			return true
		case "{{clientInfoTable}}":
			renderClientInfoTable(pdf, cfg.fontCfg, cfg.req, cfg.maxY, cfg.allowPageBreak)
			return true
		case "{{lendersTable}}":
			renderLendersTable(pdf, cfg.fontCfg, cfg.req, cfg.maxY, cfg.allowPageBreak)
			return true
		case "{{feeScheduleTable}}":
			renderFeeScheduleTable(pdf, cfg.fontCfg, cfg.req, cfg.maxY, cfg.allowPageBreak)
			return true
		default:
			return false
		}
	}

	var walkNodes func(n *xhtml.Node, fallbackAlign string, listIndent float64)
	var renderList func(listNode *xhtml.Node, ordered bool, fallbackAlign string, listIndent float64)

	renderList = func(listNode *xhtml.Node, ordered bool, fallbackAlign string, listIndent float64) {
		idx := 0
		for li := listNode.FirstChild; li != nil; li = li.NextSibling {
			if li.Type != xhtml.ElementNode || strings.ToLower(li.Data) != "li" {
				continue
			}
			idx++
			prefix := cleanText(cfg.fontCfg, "•")
			if ordered {
				prefix = fmt.Sprintf("%d.", idx)
			}

			prefixPrinted := false
			printPrefix := func() {
				if prefixPrinted {
					return
				}
				if cfg.allowPageBreak && pdf.GetY()+cfg.bodyLineH > cfg.maxY {
					pdf.AddPage()
				}
				if !cfg.allowPageBreak && pdf.GetY()+cfg.bodyLineH > cfg.maxY {
					return
				}
				y := pdf.GetY()
				pdf.SetFont(cfg.fontCfg.family, "B", cfg.bodySize)
				pdf.SetTextColor(cfg.headingColor.r, cfg.headingColor.g, cfg.headingColor.b)
				pdf.SetXY(pageMarginL+4+listIndent, y)
				pdf.CellFormat(5.5, cfg.bodyLineH, prefix, "", 0, "L", false, 0, "")
				prefixPrinted = true
			}

			liAlign := extractNodeAlign(li, fallbackAlign)
			textX := pageMarginL + 9.5 + listIndent
			textW := pageContentW - 9.5 - listIndent

			var inlineSegs []textSegment
			flushInline := func() {
				if plainFromSegs(inlineSegs) == "" {
					inlineSegs = nil
					return
				}
				printPrefix()
				renderRichWrappedTextAligned(pdf, cfg.fontCfg, textX, textW, cfg.bodyLineH, cfg.bodySize, liAlign, cfg.allowPageBreak, cfg.maxY, inlineSegs)
				pdf.Ln(1.0)
				inlineSegs = nil
			}

			for ch := li.FirstChild; ch != nil; ch = ch.NextSibling {
				if ch.Type == xhtml.ElementNode {
					chTag := strings.ToLower(ch.Data)
					if chTag == "ul" || chTag == "ol" {
						flushInline()
						renderList(ch, chTag == "ol", liAlign, listIndent+6.0)
						continue
					}
					if chTag == "p" || chTag == "div" {
						flushInline()
						var pSegs []textSegment
						collectInlineHTML(cfg.fontCfg, cfg.replacer, ch, false, false, false, false, false, 0, &cfg.defaultColor, &pSegs)
						if plainFromSegs(pSegs) != "" {
							printPrefix()
							pAlign := extractNodeAlign(ch, liAlign)
							renderRichWrappedTextAligned(pdf, cfg.fontCfg, textX, textW, cfg.bodyLineH, cfg.bodySize, pAlign, cfg.allowPageBreak, cfg.maxY, pSegs)
							pdf.Ln(1.0)
						}
						continue
					}
				}
				collectInlineHTML(cfg.fontCfg, cfg.replacer, ch, false, false, false, false, false, 0, &cfg.defaultColor, &inlineSegs)
			}
			flushInline()
		}
		pdf.Ln(1.0)
	}

	walkNodes = func(n *xhtml.Node, fallbackAlign string, listIndent float64) {
		for c := n.FirstChild; c != nil; {
			if c.Type == xhtml.TextNode || (c.Type == xhtml.ElementNode && !isBlockElementTagWithImg(strings.ToLower(c.Data))) {
				var segs []textSegment
				var rawRun strings.Builder
				for c != nil && (c.Type == xhtml.TextNode || (c.Type == xhtml.ElementNode && !isBlockElementTagWithImg(strings.ToLower(c.Data)))) {
					if c.Type == xhtml.TextNode {
						rawRun.WriteString(c.Data)
					} else if c.Type == xhtml.ElementNode {
						rawRun.WriteString(extractRawText(c))
					}
					collectInlineHTML(cfg.fontCfg, cfg.replacer, c, false, false, false, false, false, 0, &cfg.defaultColor, &segs)
					c = c.NextSibling
				}
				if plainFromSegs(segs) == "" {
					continue
				}
				if handleSpecialBlockToken(rawRun.String()) {
					continue
				}
				renderRichWrappedTextAligned(pdf, cfg.fontCfg, pageMarginL+listIndent, pageContentW-listIndent, cfg.bodyLineH, cfg.bodySize, fallbackAlign, cfg.allowPageBreak, cfg.maxY, segs)
				pdf.Ln(cfg.blockGap)
				continue
			}

			if c.Type != xhtml.ElementNode {
				c = c.NextSibling
				continue
			}

			tag := strings.ToLower(c.Data)
			align := extractNodeAlign(c, fallbackAlign)

			if lvl, isHeading := headingLevel(tag); isHeading {
				var segs []textSegment
				collectInlineHTML(cfg.fontCfg, cfg.replacer, c, true, false, false, false, false, 0, &cfg.headingColor, &segs)
				if plainFromSegs(segs) != "" {
					if cfg.allowPageBreak && pdf.GetY() > cfg.maxY-22 {
						pdf.AddPage()
					}
					if cfg.allowPageBreak || pdf.GetY()+cfg.hLineHs[lvl] <= cfg.maxY {
						pdf.Ln(cfg.headingTopGap)
						renderRichWrappedTextAligned(pdf, cfg.fontCfg, pageMarginL+listIndent, pageContentW-listIndent, cfg.hLineHs[lvl], cfg.hSizes[lvl], align, cfg.allowPageBreak, cfg.maxY, segs)
						pdf.Ln(cfg.headingBottomGap)
					}
				}
				c = c.NextSibling
				continue
			}

			switch tag {
			case "img":
				if h, ok := renderHTMLImage(pdf, c, pageMarginL+listIndent, pdf.GetY(), pageContentW-listIndent); ok {
					pdf.SetXY(pageMarginL, pdf.GetY()+h+cfg.blockGap)
				}

			case "hr":
				if cfg.allowPageBreak && pdf.GetY() > cfg.maxY-10 {
					pdf.AddPage()
				}
				if cfg.allowPageBreak || pdf.GetY()+4.2 <= cfg.maxY {
					hrStyles := parseStyleAttr(c)
					hrColor := colorBorder
					hrWidth := 0.35
					if w, col, ok := parseBorderShorthand(hrStyles["border-top"]); ok {
						hrWidth, hrColor = w, col
					} else if w, col, ok := parseBorderShorthand(hrStyles["border-bottom"]); ok {
						hrWidth, hrColor = w, col
					} else if col, ok := parseCSSColor(hrStyles["border-color"]); ok {
						hrColor = col
					} else if col, ok := parseCSSColor(hrStyles["background-color"]); ok {
						hrColor = col
					} else if col, ok := parseCSSColor(hrStyles["color"]); ok {
						hrColor = col
					}
					if hStr := hrStyles["height"]; hStr != "" {
						if hMM, ok := parseCSSLengthMM(hStr, 0); ok && hMM > 0 {
							hrWidth = math.Max(hMM, 0.25)
						}
					}
					pdf.Ln(1.8)
					y := pdf.GetY()
					pdf.SetDrawColor(hrColor.r, hrColor.g, hrColor.b)
					pdf.SetLineWidth(hrWidth)
					pdf.Line(pageMarginL, y, 210.0-pageMarginR, y)
					pdf.Ln(2.4)
				}

			case "ul", "ol":
				renderList(c, tag == "ol", align, listIndent)

			case "blockquote":
				var segs []textSegment
				collectInlineHTML(cfg.fontCfg, cfg.replacer, c, false, true, false, false, false, 0, &colorSlate600, &segs)
				if plainFromSegs(segs) != "" {
					startY := pdf.GetY()
					renderRichWrappedTextAligned(pdf, cfg.fontCfg, pageMarginL+4+listIndent, pageContentW-4-listIndent, cfg.bodyLineH, cfg.bodySize, align, cfg.allowPageBreak, cfg.maxY, segs)
					endY := pdf.GetY()
					if endY > startY {
						pdf.SetDrawColor(colorBorder.r, colorBorder.g, colorBorder.b)
						pdf.SetLineWidth(0.8)
						pdf.Line(pageMarginL+1+listIndent, startY, pageMarginL+1+listIndent, endY-1)
					}
					pdf.Ln(cfg.blockGap)
				}

			case "table":
				renderGenericHTMLTable(pdf, cfg, c)

			case "p":
				if handleSpecialBlockToken(extractRawText(c)) {
					c = c.NextSibling
					continue
				}
				var segs []textSegment
				flushPText := func() {
					if plainFromSegs(segs) != "" {
						renderRichWrappedTextAligned(pdf, cfg.fontCfg, pageMarginL+listIndent, pageContentW-listIndent, lineHForSegs(segs, cfg.bodySize, cfg.bodyLineH), cfg.bodySize, align, cfg.allowPageBreak, cfg.maxY, segs)
						segs = nil
					}
				}
				hadImg := false
				for ch := c.FirstChild; ch != nil; ch = ch.NextSibling {
					if ch.Type == xhtml.ElementNode && strings.EqualFold(ch.Data, "img") {
						flushPText()
						hadImg = true
						if h, ok := renderHTMLImage(pdf, ch, pageMarginL+listIndent, pdf.GetY(), pageContentW-listIndent); ok {
							pdf.SetXY(pageMarginL, pdf.GetY()+h+1.0)
						}
						continue
					}
					collectInlineHTML(cfg.fontCfg, cfg.replacer, ch, false, false, false, false, false, 0, &cfg.defaultColor, &segs)
				}
				if !hadImg && plainFromSegs(segs) == "" {
					if cfg.allowPageBreak || pdf.GetY()+2.5 <= cfg.maxY {
						pdf.Ln(2.5)
					}
					c = c.NextSibling
					continue
				}
				flushPText()
				pdf.Ln(cfg.blockGap)

			default:
				// Container elements like div, section, article, etc.
				walkNodes(c, align, listIndent)
				divStyles := parseStyleAttr(c)
				if bw, bcol, ok := parseBorderShorthand(divStyles["border-bottom"]); ok {
					y := pdf.GetY() + 1.0
					pdf.SetDrawColor(bcol.r, bcol.g, bcol.b)
					pdf.SetLineWidth(bw)
					pdf.Line(pageMarginL, y, 210.0-pageMarginR, y)
					pdf.SetY(y + 2.0)
				}
			}

			c = c.NextSibling
		}
	}

	walkNodes(root, cfg.defaultAlign, 0)
}

func lineHForSegs(segs []textSegment, defaultSize, defaultLineH float64) float64 {
	maxSz := 0.0
	for _, s := range segs {
		if s.text == "\n" || strings.TrimSpace(s.text) == "" {
			continue
		}
		if s.fontSize > maxSz {
			maxSz = s.fontSize
		}
	}
	if maxSz > 0 && maxSz < defaultSize-0.5 {
		return math.Max(maxSz*0.52, 4.2)
	}
	return defaultLineH
}

func renderGenericHTMLTable(pdf *fpdf.Fpdf, cfg htmlRenderConfig, tableNode *xhtml.Node) {
	type htmlCellBlock struct {
		isImg   bool
		imgNode *xhtml.Node
		segs    []textSegment
		align   string
	}
	type htmlCell struct {
		node    *xhtml.Node
		bold    bool
		align   string
		valign  string
		widthMM float64
		blocks  []htmlCellBlock
	}

	tableStyles := parseStyleAttr(tableNode)
	borderless := getAttr(tableNode, "border") == "0" ||
		strings.EqualFold(tableStyles["border"], "none") ||
		tableStyles["border"] == "0"

	var rows [][]htmlCell
	maxCols := 0

	extractCellBlocks := func(cellNode *xhtml.Node, defaultBold bool, defaultAlign string, defaultSize float64) []htmlCellBlock {
		var blocks []htmlCellBlock
		var inlineSegs []textSegment
		flushInline := func(al string) {
			if plainFromSegs(inlineSegs) == "" {
				inlineSegs = nil
				return
			}
			blocks = append(blocks, htmlCellBlock{segs: inlineSegs, align: al})
			inlineSegs = nil
		}

		var walkCell func(*xhtml.Node, bool, string)
		walkCell = func(n *xhtml.Node, b bool, al string) {
			for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
				if ch.Type == xhtml.ElementNode {
					cTag := strings.ToLower(ch.Data)
					if cTag == "img" {
						flushInline(al)
						blocks = append(blocks, htmlCellBlock{isImg: true, imgNode: ch, align: al})
						continue
					}
					if cTag == "p" || cTag == "div" || strings.HasPrefix(cTag, "h") {
						flushInline(al)
						bAlign := extractNodeAlign(ch, al)
						isH := strings.HasPrefix(cTag, "h")
						var bSegs []textSegment
						collectInlineHTML(cfg.fontCfg, cfg.replacer, ch, b || isH, false, false, false, false, defaultSize, &cfg.defaultColor, &bSegs)
						if plainFromSegs(bSegs) != "" {
							blocks = append(blocks, htmlCellBlock{segs: bSegs, align: bAlign})
						}
						continue
					}
				}
				collectInlineHTML(cfg.fontCfg, cfg.replacer, ch, b, false, false, false, false, defaultSize, &cfg.defaultColor, &inlineSegs)
			}
		}
		walkCell(cellNode, defaultBold, defaultAlign)
		flushInline(defaultAlign)
		return blocks
	}

	tableFontSize := math.Min(cfg.bodySize, 10.5)
	lineH := math.Max(cfg.bodyLineH*0.75, 4.2)
	if borderless {
		tableFontSize = math.Min(cfg.bodySize, 11.65)
		lineH = math.Max(cfg.bodyLineH*0.85, 5.2)
	}

	var collectRows func(*xhtml.Node)
	collectRows = func(n *xhtml.Node) {
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			if ch.Type != xhtml.ElementNode {
				continue
			}
			tag := strings.ToLower(ch.Data)
			if tag == "tr" {
				var row []htmlCell
				for cell := ch.FirstChild; cell != nil; cell = cell.NextSibling {
					if cell.Type != xhtml.ElementNode {
						continue
					}
					cTag := strings.ToLower(cell.Data)
					if cTag != "td" && cTag != "th" {
						continue
					}
					cStyles := parseStyleAttr(cell)
					cAlign := extractNodeAlign(cell, "L")
					cValign := strings.ToLower(getAttr(cell, "valign"))
					if va := strings.ToLower(cStyles["vertical-align"]); va != "" {
						cValign = va
					}
					var wMM float64
					if wStr := cStyles["width"]; wStr != "" {
						wMM, _ = parseCSSLengthMM(wStr, pageContentW)
					} else if wAttr := getAttr(cell, "width"); wAttr != "" {
						wMM, _ = parseCSSLengthMM(wAttr, pageContentW)
					}
					cellSize := tableFontSize
					if sz, ok := parseCSSFontSizePt(cStyles["font-size"]); ok {
						cellSize = sz
					}
					row = append(row, htmlCell{
						node:    cell,
						bold:    cTag == "th",
						align:   cAlign,
						valign:  cValign,
						widthMM: wMM,
						blocks:  extractCellBlocks(cell, cTag == "th", cAlign, cellSize),
					})
				}
				if len(row) > 0 {
					if len(row) > maxCols {
						maxCols = len(row)
					}
					rows = append(rows, row)
				}
				continue
			}
			collectRows(ch)
		}
	}
	collectRows(tableNode)

	if len(rows) == 0 || maxCols == 0 {
		return
	}

	widths := make([]float64, maxCols)
	fixedSum := 0.0
	unsetCount := 0
	for col := 0; col < maxCols; col++ {
		if col < len(rows[0]) && rows[0][col].widthMM > 0 {
			widths[col] = rows[0][col].widthMM
			fixedSum += widths[col]
		} else {
			unsetCount++
		}
	}
	if unsetCount > 0 {
		rem := math.Max(pageContentW-fixedSum, float64(unsetCount)*10.0)
		each := rem / float64(unsetCount)
		for col := 0; col < maxCols; col++ {
			if widths[col] <= 0 {
				widths[col] = each
			}
		}
	}

	padX := 3.0
	padY := 3.2
	if borderless {
		padX = 0.0
		padY = 0.3
	}

	rowCellHeights := make([][]float64, len(rows))
	rowMaxHeights := make([]float64, len(rows))
	totalTableH := 0.0
	for rIdx, row := range rows {
		maxRowH := 6.0
		cellHeights := make([]float64, len(row))
		for i, cell := range row {
			w := widths[i] - 2*padX
			if w < 5 {
				w = 5
			}
			h := 0.0
			for _, blk := range cell.blocks {
				if blk.isImg {
					if imgH, ok := measureHTMLImageHeight(pdf, blk.imgNode, w); ok {
						h += imgH + 1.0
					}
				} else {
					lines := estimateRichTextLines(pdf, cfg.fontCfg, w, tableFontSize, blk.segs)
					blkLineH := lineH
					if len(blk.segs) > 0 && blk.segs[0].fontSize > 0 {
						blkLineH = math.Max(blk.segs[0].fontSize*0.42, 3.6)
					}
					h += float64(lines)*blkLineH + 0.4
				}
			}
			cellHeights[i] = h
			if h+2*padY > maxRowH {
				maxRowH = h + 2*padY
			}
		}
		rowCellHeights[rIdx] = cellHeights
		rowMaxHeights[rIdx] = maxRowH
		totalTableH += maxRowH
	}
	if !borderless && cfg.allowPageBreak && len(rows) <= 4 && pdf.GetY()+totalTableH > cfg.maxY && totalTableH <= cfg.maxY-pageMarginT {
		pdf.AddPage()
	}

	for rIdx, row := range rows {
		startY := pdf.GetY()
		cellHeights := rowCellHeights[rIdx]
		maxRowH := rowMaxHeights[rIdx]

		if cfg.allowPageBreak && startY+maxRowH > cfg.maxY {
			pdf.AddPage()
			startY = pdf.GetY()
		} else if !cfg.allowPageBreak && startY+maxRowH > cfg.maxY {
			return
		}

		x := pageMarginL
		for i := 0; i < maxCols; i++ {
			w := widths[i]
			if !borderless {
				pdf.SetDrawColor(colorSlate600.r, colorSlate600.g, colorSlate600.b)
				pdf.SetLineWidth(0.25)
				if i < len(row) && row[i].bold {
					pdf.SetFillColor(colorNavyHdr.r, colorNavyHdr.g, colorNavyHdr.b)
					pdf.Rect(x, startY, w, maxRowH, "FD")
				} else {
					pdf.Rect(x, startY, w, maxRowH, "D")
				}
			}
			if i < len(row) {
				cell := row[i]
				cy := startY + padY
				if cell.valign == "middle" && maxRowH > cellHeights[i] {
					cy = startY + (maxRowH-cellHeights[i])/2.0
				} else if cell.valign == "bottom" && maxRowH > cellHeights[i]+padY {
					cy = startY + maxRowH - cellHeights[i] - padY
				}
				pdf.SetY(cy)
				for _, blk := range cell.blocks {
					if blk.isImg {
						imgW := w - 2*padX
						imgX := x + padX
						if blk.align == "R" {
							if tw, ok := getImageTargetWidthMM(blk.imgNode, imgW); ok && imgW > tw {
								imgX = x + padX + (imgW - tw)
							}
						} else if blk.align == "C" {
							if tw, ok := getImageTargetWidthMM(blk.imgNode, imgW); ok && imgW > tw {
								imgX = x + padX + (imgW-tw)/2.0
							}
						}
						if imgH, ok := renderHTMLImage(pdf, blk.imgNode, imgX, pdf.GetY(), imgW); ok {
							pdf.SetY(pdf.GetY() + imgH + 1.0)
						}
					} else {
						blkLineH := lineH
						if len(blk.segs) > 0 && blk.segs[0].fontSize > 0 {
							blkLineH = math.Max(blk.segs[0].fontSize*0.42, 3.6)
						}
						segs := blk.segs
						if !borderless && cell.bold {
							segs = make([]textSegment, len(blk.segs))
							copy(segs, blk.segs)
							for si := range segs {
								c := colorWhite
								segs[si].color = &c
							}
						}
						renderRichWrappedTextAligned(pdf, cfg.fontCfg, x+padX, w-2*padX, blkLineH, tableFontSize, blk.align, false, startY+maxRowH+2.0, segs)
					}
				}
			}
			x += w
		}
		pdf.SetXY(pageMarginL, startY+maxRowH)
	}

	if bw, bcol, ok := parseBorderShorthand(tableStyles["border-bottom"]); ok {
		y := pdf.GetY() + 1.5
		pdf.SetDrawColor(bcol.r, bcol.g, bcol.b)
		pdf.SetLineWidth(bw)
		pdf.Line(pageMarginL, y, 210.0-pageMarginR, y)
		pdf.SetXY(pageMarginL, y+2.0)
	} else {
		pdf.Ln(cfg.blockGap)
	}
}

func getImageTargetWidthMM(imgNode *xhtml.Node, maxW float64) (float64, bool) {
	styles := parseStyleAttr(imgNode)
	targetW := 35.0
	if wStr := styles["width"]; wStr != "" {
		if w, ok := parseCSSLengthMM(wStr, maxW); ok {
			targetW = w
		}
	} else if wAttr := getAttr(imgNode, "width"); wAttr != "" {
		if w, ok := parseCSSLengthMM(wAttr, maxW); ok {
			targetW = w
		}
	}
	if maxW > 0 && targetW > maxW {
		targetW = maxW
	}
	return targetW, true
}

func measureHTMLImageHeight(pdf *fpdf.Fpdf, imgNode *xhtml.Node, maxW float64) (float64, bool) {
	src := getAttr(imgNode, "src")
	if src == "" {
		return 0, false
	}
	targetW, _ := getImageTargetWidthMM(imgNode, maxW)
	var key string
	if strings.HasPrefix(src, "data:image/") {
		var ok bool
		key, _, ok = registerInlineDataImage(pdf, src)
		if !ok {
			return 0, false
		}
	} else {
		cleanSrc := strings.TrimPrefix(src, "/")
		if cleanSrc == "logo.png" || strings.HasSuffix(cleanSrc, "settlexpert-logo.png") {
			cleanSrc = "settlexpert-logo.png"
		}
		imgType := "PNG"
		if strings.HasSuffix(strings.ToLower(cleanSrc), ".jpg") || strings.HasSuffix(strings.ToLower(cleanSrc), ".jpeg") {
			imgType = "JPG"
		}
		if diskPath := resolveAssetPath(cleanSrc); diskPath != "" {
			key = diskPath
			if pdf.GetImageInfo(key) == nil {
				if raw, err := os.ReadFile(diskPath); err == nil {
					pdf.RegisterImageOptionsReader(key, fpdf.ImageOptions{ImageType: imgType}, bytes.NewReader(raw))
				}
			}
		} else if assetBytes, err := assets.Files.ReadFile(cleanSrc); err == nil {
			key = cleanSrc
			if pdf.GetImageInfo(key) == nil {
				pdf.RegisterImageOptionsReader(key, fpdf.ImageOptions{ImageType: imgType}, bytes.NewReader(assetBytes))
			}
		}
	}
	if key != "" {
		if info := pdf.GetImageInfo(key); info != nil && info.Width() > 0 {
			return targetW * (info.Height() / info.Width()), true
		}
	}
	return 12.0, true
}

func estimateRichTextLines(pdf *fpdf.Fpdf, fontCfg pdfFontConfig, maxW, defaultSize float64, segs []textSegment) int {
	lines := 1
	curW := 0.0
	for _, seg := range segs {
		if seg.text == "\n" {
			lines++
			curW = 0
			continue
		}
		sz := defaultSize
		if seg.fontSize > 0 {
			sz = seg.fontSize
		}
		style := ""
		if seg.bold {
			style += "B"
		}
		if seg.italic {
			style += "I"
		}
		fam := fontCfg.family
		if seg.mono {
			fam = "Courier"
			sz = math.Max(sz-0.5, 6.0)
		}
		pdf.SetFont(fam, style, sz)
		for _, part := range strings.Split(strings.ReplaceAll(seg.text, "\r\n", "\n"), "\n") {
			for _, w := range strings.Fields(part) {
				ww := pdf.GetStringWidth(w + " ")
				if curW > 0 && curW+ww > maxW {
					lines++
					curW = ww
				} else {
					curW += ww
				}
			}
		}
	}
	return lines
}

type tableCellSpec struct {
	text  string
	bold  bool
	mono  bool
	align string
	color rgbColor
}

func wrapPlainText(pdf *fpdf.Fpdf, text string, maxW float64) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if maxW <= 1.0 {
		return []string{text}
	}
	paragraphs := strings.Split(text, "\n")
	var out []string
	for _, para := range paragraphs {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		cur := ""
		for _, w := range words {
			candidate := w
			if cur != "" {
				candidate = cur + " " + w
			}
			if pdf.GetStringWidth(candidate) <= maxW {
				cur = candidate
				continue
			}
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			if pdf.GetStringWidth(w) <= maxW {
				cur = w
				continue
			}
			// Split single unbreakable word across lines by rune width
			runes := []rune(w)
			chunk := ""
			for _, r := range runes {
				next := chunk + string(r)
				if chunk != "" && pdf.GetStringWidth(next) > maxW {
					out = append(out, chunk)
					chunk = string(r)
				} else {
					chunk = next
				}
			}
			cur = chunk
		}
		if cur != "" {
			out = append(out, cur)
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

func renderTableRow(
	pdf *fpdf.Fpdf,
	fontCfg pdfFontConfig,
	widths []float64,
	cells []tableCellSpec,
	minRowH, lineH, fontSize float64,
	fillColor *rgbColor,
	maxY float64,
	allowPageBreak bool,
	onPageBreak func(),
) {
	const (
		padX = 3.0
		padY = 1.1
	)

	wrapped := make([][]string, len(cells))
	maxLines := 1
	cellFont := func(cell tableCellSpec) (string, string, float64, string) {
		style := ""
		if cell.bold {
			style = "B"
		}
		if cell.mono {
			return "Courier", style, math.Max(fontSize-0.3, 6.0), sanitizeForLatin1PDF(cell.text)
		}
		return fontCfg.family, style, fontSize, cell.text
	}

	for i, cell := range cells {
		fam, style, sz, txt := cellFont(cell)
		pdf.SetFont(fam, style, sz)
		availW := widths[i] - 2*padX
		lines := wrapPlainText(pdf, txt, availW)
		wrapped[i] = lines
		if len(lines) > maxLines {
			maxLines = len(lines)
		}
	}

	rowH := math.Max(minRowH, float64(maxLines)*lineH+2*padY)
	if allowPageBreak && pdf.GetY()+rowH > maxY {
		pdf.AddPage()
		if onPageBreak != nil {
			onPageBreak()
		}
	} else if !allowPageBreak && pdf.GetY()+rowH > maxY {
		return
	}

	startY := pdf.GetY()
	x := pageMarginL
	prevMargin := pdf.GetCellMargin()
	pdf.SetCellMargin(0)
	defer pdf.SetCellMargin(prevMargin)

	pdf.SetDrawColor(colorSlate600.r, colorSlate600.g, colorSlate600.b)
	pdf.SetLineWidth(0.25)

	for i, cell := range cells {
		w := widths[i]
		if fillColor != nil {
			pdf.SetFillColor(fillColor.r, fillColor.g, fillColor.b)
			pdf.Rect(x, startY, w, rowH, "FD")
		} else {
			pdf.Rect(x, startY, w, rowH, "D")
		}

		fam, style, sz, _ := cellFont(cell)
		pdf.SetFont(fam, style, sz)
		pdf.SetTextColor(cell.color.r, cell.color.g, cell.color.b)

		lines := wrapped[i]
		textBlockH := float64(len(lines)) * lineH
		lineY := startY + (rowH-textBlockH)/2.0

		for _, line := range lines {
			pdf.SetXY(x+padX, lineY)
			pdf.CellFormat(w-2*padX, lineH, line, "", 0, cell.align, false, 0, "")
			lineY += lineH
		}
		x += w
	}

	pdf.SetXY(pageMarginL, startY+rowH)
}

func renderSignatureBlock(pdf *fpdf.Fpdf, fontCfg pdfFontConfig, clientName string, maxY float64, allowPageBreak bool) {
	if allowPageBreak && pdf.GetY() > maxY-36 {
		pdf.AddPage()
	}
	prevMargin := pdf.GetCellMargin()
	pdf.SetCellMargin(0)
	defer pdf.SetCellMargin(prevMargin)

	pdf.Ln(6)
	y := pdf.GetY()
	col2X := pageMarginL + 95
	col1W := 88.0
	col2W := 85.0

	pdf.SetFont(fontCfg.family, "B", 12.35)
	pdf.SetTextColor(colorSlate950.r, colorSlate950.g, colorSlate950.b)
	pdf.SetXY(pageMarginL, y)
	pdf.CellFormat(col1W, 6.2, "FIRST PARTY", "", 0, "L", false, 0, "")
	pdf.SetXY(col2X, y)
	pdf.CellFormat(col2W, 6.2, "SECOND PARTY", "", 1, "L", false, 0, "")

	pdf.Ln(2.0)
	y = pdf.GetY()

	pdf.SetFont(fontCfg.family, "B", 11.65)
	pdf.SetTextColor(colorSlate900.r, colorSlate900.g, colorSlate900.b)
	nameLabelW := pdf.GetStringWidth("NAME: ")

	pdf.SetXY(pageMarginL, y)
	pdf.CellFormat(nameLabelW, 6.0, "NAME: ", "", 0, "L", false, 0, "")
	leftLines := wrapPlainText(pdf, "SettleXpert LLP", col1W-nameLabelW)
	for idx, line := range leftLines {
		pdf.SetXY(pageMarginL+nameLabelW, y+float64(idx)*5.6)
		pdf.CellFormat(col1W-nameLabelW, 5.6, line, "", 0, "L", false, 0, "")
	}

	pdf.SetXY(col2X, y)
	pdf.CellFormat(nameLabelW, 6.0, "NAME: ", "", 0, "L", false, 0, "")
	rightLines := wrapPlainText(pdf, valueOrDash(cleanText(fontCfg, clientName)), col2W-nameLabelW)
	for idx, line := range rightLines {
		pdf.SetXY(col2X+nameLabelW, y+float64(idx)*5.6)
		pdf.CellFormat(col2W-nameLabelW, 5.6, line, "", 0, "L", false, 0, "")
	}

	maxNameLines := len(leftLines)
	if len(rightLines) > maxNameLines {
		maxNameLines = len(rightLines)
	}
	pdf.SetXY(pageMarginL, y+float64(maxNameLines)*5.6+5.5)

	sigY := pdf.GetY()
	pdf.SetFont(fontCfg.family, "", 11.65)
	pdf.SetXY(pageMarginL, sigY)
	pdf.CellFormat(col1W, 6.0, "Signature: _______________________", "", 0, "L", false, 0, "")
	pdf.SetXY(col2X, sigY)
	pdf.CellFormat(col2W, 6.0, "Signature: _______________________", "", 1, "L", false, 0, "")
	pdf.Ln(3)
}

func renderClientInfoTable(pdf *fpdf.Fpdf, fontCfg pdfFontConfig, req CreateAgreementRequest, maxY float64, allowPageBreak bool) {
	const tableFontSize = 9.85
	if allowPageBreak && pdf.GetY()+52 > maxY {
		pdf.AddPage()
	}
	col1W := 56.0
	col2W := pageContentW - col1W
	widths := []float64{col1W, col2W}

	drawHeader := func() {
		renderTableRow(
			pdf,
			fontCfg,
			widths,
			[]tableCellSpec{
				{text: "Items", bold: true, align: "L", color: rgbColor{255, 255, 255}},
				{text: "Details", bold: true, align: "L", color: rgbColor{255, 255, 255}},
			},
			7.2, 4.4, tableFontSize, &colorNavyHdr, maxY, false, nil,
		)
	}
	drawHeader()

	clientRows := []struct {
		label string
		val   string
		bold  bool
	}{
		{"Name", valueOrDash(cleanText(fontCfg, req.Personal.FullName)), true},
		{"PAN Number", valueOrDash(strings.ToUpper(req.Personal.PANNumber)), true},
		{"Date of Birth", formatPDFDate(req.Personal.DOB), false},
		{"Phone Number", valueOrDash(req.Personal.Phone), false},
		{"Email", valueOrDash(cleanText(fontCfg, req.Personal.Email)), false},
		{"Start Date", formatTimePtrPDF(req.Agreement.StartDate), false},
	}

	for _, r := range clientRows {
		renderTableRow(
			pdf,
			fontCfg,
			widths,
			[]tableCellSpec{
				{text: r.label, bold: true, align: "L", color: colorSlate950},
				{text: r.val, bold: r.bold, align: "L", color: colorSlate950},
			},
			6.8, 4.4, tableFontSize, nil, maxY, allowPageBreak, drawHeader,
		)
	}
	pdf.Ln(3)
}

func renderLendersTable(pdf *fpdf.Fpdf, fontCfg pdfFontConfig, req CreateAgreementRequest, maxY float64, allowPageBreak bool) {
	const tableFontSize = 9.85
	if allowPageBreak && pdf.GetY()+24 > maxY {
		pdf.AddPage()
	}
	lCol1 := 66.0
	lCol2 := 62.0
	lCol3 := pageContentW - lCol1 - lCol2
	widths := []float64{lCol1, lCol2, lCol3}

	drawHeader := func() {
		renderTableRow(
			pdf,
			fontCfg,
			widths,
			[]tableCellSpec{
				{text: "Lender Name*", bold: true, align: "L", color: rgbColor{255, 255, 255}},
				{text: "Loan Type (PL/CC)", bold: true, align: "L", color: rgbColor{255, 255, 255}},
				{text: "Loan Amt (Balance)", bold: true, align: "R", color: rgbColor{255, 255, 255}},
			},
			7.2, 4.4, tableFontSize, &colorNavyHdr, maxY, false, nil,
		)
	}
	drawHeader()

	var totalOutstanding float64
	if len(req.Lenders) == 0 {
		renderTableRow(
			pdf,
			fontCfg,
			[]float64{pageContentW},
			[]tableCellSpec{
				{text: "No lenders selected", bold: false, align: "C", color: colorSlate500},
			},
			6.8, 4.4, tableFontSize, nil, maxY, allowPageBreak, drawHeader,
		)
	} else {
		for _, l := range req.Lenders {
			renderTableRow(
				pdf,
				fontCfg,
				widths,
				[]tableCellSpec{
					{text: valueOrDash(cleanText(fontCfg, l.LenderName)), bold: true, align: "L", color: colorSlate950},
					{text: valueOrDash(cleanText(fontCfg, l.LoanType)), bold: false, align: "L", color: colorSlate950},
					{text: formatIndianNumber(l.OutstandingAmount), bold: true, align: "R", color: colorSlate950},
				},
				6.8, 4.4, tableFontSize, nil, maxY, allowPageBreak, drawHeader,
			)
			totalOutstanding += l.OutstandingAmount
		}
	}

	renderTableRow(
		pdf,
		fontCfg,
		[]float64{lCol1 + lCol2, lCol3},
		[]tableCellSpec{
			{text: "Total", bold: true, align: "L", color: colorSlate950},
			{text: formatIndianNumber(totalOutstanding), bold: true, align: "R", color: colorSlate950},
		},
		7.2, 4.6, 10.55, &colorRowTint, maxY, allowPageBreak, drawHeader,
	)
	pdf.Ln(2.5)
}

func scheduleDueDate(start time.Time, offset int) time.Time {
	first := time.Date(start.Year(), start.Month()+time.Month(offset), 1, 0, 0, 0, 0, start.Location())
	day := min(start.Day(), first.AddDate(0, 1, -1).Day())
	return first.AddDate(0, 0, day-1)
}

func renderFeeScheduleTable(pdf *fpdf.Fpdf, fontCfg pdfFontConfig, req CreateAgreementRequest, maxY float64, allowPageBreak bool) {
	const tableFontSize = 11.0
	months := 1
	if req.Agreement.Duration > 0 {
		months = req.Agreement.Duration
		if months > maxFeeScheduleMonths {
			months = maxFeeScheduleMonths
		}
	}

	baseDate := time.Now().Local()
	if req.Agreement.StartDate != nil && !req.Agreement.StartDate.IsZero() {
		baseDate = *req.Agreement.StartDate
	}

	c1, c2, c3 := 44.0, 72.0, pageContentW-116.0
	widths := []float64{c1, c2, c3}

	drawScheduleHeader := func() {
		renderTableRow(
			pdf,
			fontCfg,
			widths,
			[]tableCellSpec{
				{text: "Month", bold: true, align: "C", color: colorWhite},
				{text: "Consultancy Fees", bold: true, align: "C", color: colorWhite},
				{text: "Due Date", bold: true, align: "C", color: colorWhite},
			},
			8.0, 4.8, tableFontSize, &colorNavyHdr, maxY, false, nil,
		)
	}

	if allowPageBreak && pdf.GetY()+18 > maxY {
		pdf.AddPage()
	}
	drawScheduleHeader()

	feeStr := "Rs. " + formatIndianNumber(req.Agreement.ConsultingFees)
	for i := 0; i < months; i++ {
		due := scheduleDueDate(baseDate, i).Format("02 Jan 2006")
		renderTableRow(
			pdf,
			fontCfg,
			widths,
			[]tableCellSpec{
				{text: strconv.Itoa(i + 1), bold: true, align: "C", color: colorSlate950},
				{text: feeStr, bold: true, align: "C", color: colorSlate950},
				{text: due, bold: false, align: "C", color: colorSlate950},
			},
			7.6, 4.6, tableFontSize, nil, maxY, allowPageBreak, drawScheduleHeader,
		)
	}
	pdf.Ln(3)
}

func renderRichWrappedTextAligned(pdf *fpdf.Fpdf, fontCfg pdfFontConfig, x, maxW, lineH, fontSize float64, align string, allowPageBreak bool, maxY float64, segs []textSegment) {
	type wordToken struct {
		text      string
		bold      bool
		italic    bool
		underline bool
		strike    bool
		mono      bool
		fontSize  float64
		color     rgbColor
		space     bool
		newline   bool
	}

	var tokens []wordToken
	for _, seg := range segs {
		if seg.text == "\n" {
			tokens = append(tokens, wordToken{newline: true})
			continue
		}
		norm := strings.ReplaceAll(seg.text, "\r\n", "\n")
		norm = strings.ReplaceAll(norm, "\r", "\n")

		c := colorSlate800
		if seg.color != nil {
			c = *seg.color
		}
		i := 0
		for i < len(norm) {
			if norm[i] == '\n' {
				tokens = append(tokens, wordToken{newline: true})
				i++
				continue
			}
			if norm[i] == ' ' || norm[i] == '\t' {
				j := i
				for j < len(norm) && (norm[j] == ' ' || norm[j] == '\t') {
					j++
				}
				tokens = append(tokens, wordToken{
					text:      " ",
					bold:      seg.bold,
					italic:    seg.italic,
					underline: seg.underline,
					strike:    seg.strike,
					mono:      seg.mono,
					fontSize:  seg.fontSize,
					color:     c,
					space:     true,
				})
				i = j
				continue
			}
			if strings.HasPrefix(norm[i:], "\u00a0") {
				tokens = append(tokens, wordToken{
					text:      " ",
					bold:      seg.bold,
					italic:    seg.italic,
					underline: seg.underline,
					strike:    seg.strike,
					mono:      seg.mono,
					fontSize:  seg.fontSize,
					color:     c,
					space:     true,
				})
				i += len("\u00a0")
				continue
			}
			j := i
			for j < len(norm) && norm[j] != '\n' && norm[j] != ' ' && norm[j] != '\t' && !strings.HasPrefix(norm[j:], "\u00a0") {
				j++
			}
			tokens = append(tokens, wordToken{
				text:      norm[i:j],
				bold:      seg.bold,
				italic:    seg.italic,
				underline: seg.underline,
				strike:    seg.strike,
				mono:      seg.mono,
				fontSize:  seg.fontSize,
				color:     c,
			})
			i = j
		}
	}

	fontStyle := func(t wordToken) string {
		style := ""
		if t.bold {
			style += "B"
		}
		if t.italic {
			style += "I"
		}
		if t.underline {
			style += "U"
		}
		if t.strike {
			style += "S"
		}
		return style
	}

	tokenFont := func(t wordToken) (string, float64, string) {
		sz := fontSize
		if t.fontSize > 0 {
			sz = t.fontSize
		}
		if t.mono {
			return "Courier", math.Max(sz-0.5, 6.0), sanitizeForLatin1PDF(t.text)
		}
		return fontCfg.family, sz, t.text
	}

	measureToken := func(t wordToken) float64 {
		fam, sz, txt := tokenFont(t)
		pdf.SetFont(fam, fontStyle(t), sz)
		return pdf.GetStringWidth(txt)
	}

	drawLine := func(line []wordToken, isLast bool) bool {
		for len(line) > 0 && line[len(line)-1].space {
			line = line[:len(line)-1]
		}
		if pdf.GetY()+lineH > maxY {
			if allowPageBreak {
				pdf.AddPage()
			} else {
				return false
			}
		}
		prevMargin := pdf.GetCellMargin()
		pdf.SetCellMargin(0)

		totalW := 0.0
		spaceCount := 0
		widths := make([]float64, len(line))
		for idx, t := range line {
			w := measureToken(t)
			widths[idx] = w
			totalW += w
			if t.space {
				spaceCount++
			}
		}

		startX := x
		extraPerSpace := 0.0
		switch align {
		case "C":
			if maxW > totalW {
				startX = x + (maxW-totalW)/2
			}
		case "R":
			if maxW > totalW {
				startX = x + (maxW - totalW)
			}
		case "J":
			if !isLast && spaceCount > 0 && maxW > totalW {
				extraPerSpace = (maxW - totalW) / float64(spaceCount)
			}
		}

		pdf.SetX(startX)
		for idx, t := range line {
			fam, sz, txt := tokenFont(t)
			pdf.SetFont(fam, fontStyle(t), sz)
			pdf.SetTextColor(t.color.r, t.color.g, t.color.b)
			w := widths[idx]
			if t.space && extraPerSpace > 0 {
				w += extraPerSpace
			}
			pdf.CellFormat(w, lineH, txt, "", 0, "L", false, 0, "")
		}
		pdf.SetCellMargin(prevMargin)
		pdf.Ln(lineH)
		return true
	}

	// Keep currency prefix ("Rs." / "INR") glued to the following amount token
	merged := make([]wordToken, 0, len(tokens))
	for i := 0; i < len(tokens); i++ {
		if i+2 < len(tokens) &&
			(tokens[i].text == "Rs." || tokens[i].text == "INR") &&
			tokens[i+1].space && !tokens[i+2].space && !tokens[i+2].newline &&
			tokens[i].bold == tokens[i+2].bold && tokens[i].mono == tokens[i+2].mono {
			combined := tokens[i]
			combined.text = tokens[i].text + " " + tokens[i+2].text
			merged = append(merged, combined)
			i += 2
			continue
		}
		merged = append(merged, tokens[i])
	}
	tokens = merged

	var curLine []wordToken
	curW := 0.0

	for _, tok := range tokens {
		if tok.newline {
			if len(curLine) > 0 {
				if !drawLine(curLine, true) {
					return
				}
				curLine = nil
				curW = 0
			} else {
				if pdf.GetY()+lineH > maxY {
					if allowPageBreak {
						pdf.AddPage()
					} else {
						return
					}
				}
				pdf.Ln(lineH * 0.5)
			}
			continue
		}

		if tok.space && len(curLine) == 0 {
			continue
		}

		tw := measureToken(tok)
		if !tok.space && len(curLine) > 0 && curW+tw > maxW {
			if !drawLine(curLine, false) {
				return
			}
			curLine = nil
			curW = 0
		}
		if tok.space && len(curLine) == 0 {
			continue
		}

		// Split single unbreakable word wider than maxW by rune boundaries
		if !tok.space && tw > maxW && maxW > 1.0 {
			runes := []rune(tok.text)
			chunk := ""
			for _, r := range runes {
				candidate := tok
				candidate.text = chunk + string(r)
				cw := measureToken(candidate)
				if chunk != "" && cw > maxW {
					part := tok
					part.text = chunk
					if !drawLine([]wordToken{part}, false) {
						return
					}
					chunk = string(r)
				} else {
					chunk = candidate.text
				}
			}
			if chunk != "" {
				rem := tok
				rem.text = chunk
				curLine = append(curLine, rem)
				curW = measureToken(rem)
			}
			continue
		}

		curLine = append(curLine, tok)
		curW += tw
	}
	if len(curLine) > 0 {
		drawLine(curLine, true)
	}
}

func buildPlaceholderReplacements(req CreateAgreementRequest, preparedBy string) map[string]string {
	var lendersLines []string
	var totalOutstanding float64
	for i, l := range req.Lenders {
		name := strings.TrimSpace(l.LenderName)
		if name == "" {
			continue
		}
		loanType := strings.TrimSpace(l.LoanType)
		if loanType == "" {
			loanType = "Loan"
		}
		lendersLines = append(lendersLines, fmt.Sprintf("%d. %s - %s - Rs. %s", i+1, name, loanType, formatIndianNumber(l.OutstandingAmount)))
		totalOutstanding += l.OutstandingAmount
	}

	lendersList := "None"
	if len(lendersLines) > 0 {
		lendersList = strings.Join(lendersLines, ", ")
	}

	months := 1
	if req.Agreement.Duration > 0 {
		months = req.Agreement.Duration
	}
	totalFee := req.Agreement.ConsultingFees * float64(months)

	return map[string]string{
		"{{fullName}}":           valueOrDash(req.Personal.FullName),
		"{{panNumber}}":          valueOrDash(strings.ToUpper(req.Personal.PANNumber)),
		"{{dob}}":                formatPDFDate(req.Personal.DOB),
		"{{phone}}":              valueOrDash(req.Personal.Phone),
		"{{email}}":              valueOrDash(req.Personal.Email),
		"{{fullAddress}}":        valueOrDash(req.Personal.FullAddress),
		"{{startDate}}":          formatTimePtrPDF(req.Agreement.StartDate),
		"{{lendersList}}":        lendersList,
		"{{totalOutstanding}}":   "Rs. " + formatIndianNumber(totalOutstanding),
		"{{duration}}":           formatDurationDisplay(req.Agreement.Duration),
		"{{resolutionDuration}}": formatDurationDisplay(req.Agreement.ResolutionDuration),
		"{{consultingFees}}":     "Rs. " + formatIndianNumber(req.Agreement.ConsultingFees),
		"{{totalConsultingFee}}": "Rs. " + formatIndianNumber(totalFee),
		"{{monthlyIncome}}":      "Rs. " + formatIndianNumber(req.Agreement.MonthlyIncome),
		"{{executedDate}}":       formatTimePtrPDF(req.Agreement.ExecutedDate),
		"{{preparedBy}}":         valueOrDash(preparedBy),
	}
}

func formatDurationDisplay(months int) string {
	if months <= 0 {
		return "-"
	}
	if months == 1 {
		return "1 Month"
	}
	return fmt.Sprintf("%d Months", months)
}

func formatIndianNumber(amount float64) string {
	n := int64(math.Round(amount))
	if n == 0 {
		return "0"
	}
	if n < 0 {
		return "-" + formatIndianNumber(float64(-n))
	}
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	lastThree := s[len(s)-3:]
	rest := s[:len(s)-3]
	var parts []string
	for len(rest) > 2 {
		parts = append([]string{rest[len(rest)-2:]}, parts...)
		rest = rest[:len(rest)-2]
	}
	if rest != "" {
		parts = append([]string{rest}, parts...)
	}
	return strings.Join(parts, ",") + "," + lastThree
}

func valueOrDash(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "-"
	}
	return s
}

func formatTimePtrPDF(t *time.Time) string {
	if t == nil || t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02")
}

func formatPDFDate(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "-"
	}
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		return parsed.Local().Format("2006-01-02")
	}
	if len(raw) >= 10 {
		return raw[:10]
	}
	return raw
}

func sanitizeForLatin1PDF(s string) string {
	replacer := strings.NewReplacer(
		"₹", "Rs. ",
		"—", "-",
		"–", "-",
		"•", "-",
		"’", "'",
		"‘", "'",
		"“", "\"",
		"”", "\"",
		"…", "...",
	)
	return replacer.Replace(s)
}
