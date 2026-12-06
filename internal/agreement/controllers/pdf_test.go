package controllers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	leadmodels "lead-crm/backend/internal/lead/models"

	"github.com/gin-gonic/gin"
	"github.com/go-pdf/fpdf"
)

func TestBuildAgreementPDFBytes(t *testing.T) {
	execDate := time.Date(2026, 11, 26, 10, 0, 0, 0, time.Local)
	req := CreateAgreementRequest{
		LeadID: "65f1a2b3c4d5e6f7a8b9c0d1",
		Personal: AgreementPersonalInput{
			FullName:    "SANCHITA CHATTERJEE",
			PANNumber:   "BTWPC6838E",
			DOB:         "1990-01-01",
			Phone:       "+91 70441 18629",
			Email:       "acsanchita@gmail.com",
			FullAddress: "17/A, Ram Ratan Bose Lane\nKolkata, West Bengal - 700004",
		},
		Lenders: []leadmodels.Lender{
			{LenderName: "HDFC Bank", LoanType: "Personal Loan", OutstandingAmount: 150000},
			{LenderName: "ICICI Bank", LoanType: "Credit Card", OutstandingAmount: 80000},
		},
		Agreement: AgreementDetailsInput{
			Duration:           6,
			ResolutionDuration: 8,
			ConsultingFees:     7500,
			StartDate:          &execDate,
			ExecutedDate:       &execDate,
			MonthlyIncome:      45000,
		},
	}

	htmlHeader := `<p style="text-align: right"><strong>SETTLEXPERT LLP</strong> | Page {{page}} of {{totalPages}}</p><hr>`
	htmlBody := `<h2 style="text-align: center"><u>CONSULTANCY AGREEMENT</u></h2><p>Executed on <strong>{{executedDate}}</strong> for <em>{{fullName}}</em>.</p><ul><li>First bullet</li><li>Second <strong>bold</strong> bullet</li></ul><ol><li>Numbered item</li></ol><hr><blockquote>Important quote</blockquote><p>{{signatureBlock}}</p><p>{{pageBreak}}</p><h2 style="text-align: center"><u>Annexure A</u></h2><p>{{clientInfoTable}}</p><p>{{lendersTable}}</p><p>{{pageBreak}}</p><h2 style="text-align: center"><u>Annexure B</u></h2><p>{{feeScheduleTable}}</p>`
	htmlFooter := `<p style="text-align: center">Email: info@settlexpert.com | Phone: +91 89292 23949 | Website: www.settlexpert.com  •  Page {{page}} of {{totalPages}}</p>`

	pdfBytes, err := buildAgreementPDFBytes(htmlHeader, htmlBody, htmlFooter, req, "Dhruv Consultant")
	if err != nil {
		t.Fatalf("buildAgreementPDFBytes failed: %v", err)
	}
	if len(pdfBytes) < 1000 || string(pdfBytes[:5]) != "%PDF-" {
		t.Fatalf("unexpected PDF output: len=%d", len(pdfBytes))
	}
}

func TestBuildFull11PageAgreementPDF(t *testing.T) {
	execDate := time.Date(2026, 11, 26, 10, 0, 0, 0, time.Local)
	req := CreateAgreementRequest{
		LeadID: "65f1a2b3c4d5e6f7a8b9c0d1",
		Personal: AgreementPersonalInput{
			FullName:    "SANCHITA CHATTERJEE",
			PANNumber:   "BTWPC6838E",
			DOB:         "1990-01-01",
			Phone:       "+91 70441 18629",
			Email:       "acsanchita@gmail.com",
			FullAddress: "17/A, Ram Ratan Bose Lane, Kolkata, West Bengal - 700004",
		},
		Lenders: []leadmodels.Lender{
			{LenderName: "HDFC Bank", LoanType: "Personal Loan", OutstandingAmount: 150000},
			{LenderName: "ICICI Bank", LoanType: "Credit Card", OutstandingAmount: 80000},
			{LenderName: "Axis Bank", LoanType: "Personal Loan", OutstandingAmount: 120000},
		},
		Agreement: AgreementDetailsInput{
			Duration:           6,
			ResolutionDuration: 8,
			ConsultingFees:     7500,
			StartDate:          &execDate,
			ExecutedDate:       &execDate,
			MonthlyIncome:      45000,
		},
	}

	htmlHeader := `<p style="text-align: right"><strong>SETTLEXPERT LLP</strong> • Page {{page}} of {{totalPages}}</p><hr>`
	htmlBody := `<h1 style="text-align: center;"><u>CONSULTANCY AGREEMENT</u></h1>` +
		`<p>This Consultancy Agreement ("Agreement") is executed on <strong>{{executedDate}}</strong> between:</p>` +
		`<p><strong>M/s. SettleXpert LLP</strong>, having its registered/operations office at <strong>CB-201, Naraina Vihar, Ring Road, New Delhi, Delhi, India</strong>, hereinafter referred to as the <strong>"First Party"</strong> or the <strong>"Company"</strong>, which expression shall, unless repugnant to the context, include its successors, affiliates and permitted assigns.</p>` +
		`<p><strong>AND</strong></p>` +
		`<p><strong>{{fullName}}</strong>, residing at <strong>{{fullAddress}}</strong>, Date of Birth: <strong>{{dob}}</strong>, Mobile No.: <strong>{{phone}}</strong>, Email ID: <strong>{{email}}</strong>, hereinafter referred to as the <strong>"Second Party"</strong> or the <strong>"Client"</strong>.</p>` +
		`<p>The Company and the Client are hereinafter collectively referred to as the <strong>"Parties"</strong> and individually as a <strong>"Party"</strong>.</p>` +
		`<p><strong>WHEREAS,</strong> the Company is engaged in providing financial consultancy and debt resolution advisory services to individuals experiencing financial hardship and requiring professional assistance in managing their unsecured debt obligations.</p>` +
		`<p><strong>WHEREAS,</strong> the Client has represented that they are presently facing financial constraints and have voluntarily approached the Company seeking professional guidance and consultancy for resolving their outstanding unsecured loan and/or credit obligations.</p>` +
		`<p><strong>WHEREAS,</strong> after discussions regarding the Client’s financial circumstances, the Parties have mutually agreed to enter into this Agreement to define the scope of consultancy services, rights, obligations and responsibilities of both Parties.</p>` +
		`<p><strong>NOW, THEREFORE,</strong> in consideration of the mutual promises and covenants contained herein, the Parties agree as follows:</p>` +
		`<h3>1. PURPOSE OF THE AGREEMENT</h3>` +
		`<p>The purpose of this Agreement is to appoint the Company as the Client’s financial consultancy partner for providing advisory assistance, negotiation support and debt resolution consultancy in relation to the debt accounts specifically identified in <strong>Annexure A</strong>.</p>` +
		`<p>The Company shall provide consultancy services based upon the information, documents and financial details supplied by the Client. The services provided under this Agreement are advisory and consultancy-based in nature and are intended to assist the Client in communicating with lenders, understanding available resolution options and working towards an amicable resolution of outstanding liabilities.</p>` +
		`<p>The Client acknowledges that the Company does not operate as a lender, financial institution, recovery agency or guarantor and shall provide only professional consultancy and assistance within the scope of this Agreement.</p>` +
		`<h3>2. SCOPE OF CONSULTANCY SERVICES</h3>` +
		`<p>Subject to the terms and conditions of this Agreement, the Company shall provide consultancy services including, but not limited to:</p>` +
		`<p><strong>a.</strong> Reviewing and evaluating the Client’s financial position and outstanding unsecured liabilities.</p>` +
		`<p><strong>b.</strong> Advising the Client regarding potential debt resolution options based on the financial information and documents provided by the Client.</p>` +
		`<p><strong>c.</strong> Assisting the Client in developing a practical financial strategy for addressing and resolving outstanding debts.</p>` +
		`<p><strong>d.</strong> Communicating and negotiating with lenders or their authorised representatives wherever such communication or negotiation has been duly authorised by the Client.</p>` +
		`<p><strong>e.</strong> Providing general guidance regarding applicable banking practices, borrower rights and available grievance redressal mechanisms.</p>` +
		`<p><strong>f.</strong> Assisting the Client with drafting representations, replies, requests and other communications intended for lenders or authorised recovery representatives.</p>` +
		`<p><strong>g.</strong> Providing reasonable guidance in situations involving recovery-related harassment or communications that may be inconsistent with applicable regulatory guidelines.</p>` +
		`<p><strong>h.</strong> Keeping the Client informed about significant communications, proposals or settlement offers received from lenders concerning the accounts covered under this Agreement.</p>` +
		`<p>The services provided under this Agreement shall remain limited to the lenders and loan accounts specifically mentioned in <strong>Annexure A</strong> unless otherwise mutually agreed upon in writing by the Parties.</p>` +
		`<h3>3. OBLIGATIONS OF THE COMPANY</h3>` +
		`<p>The Company shall make reasonable professional efforts to provide financial consultancy services throughout the tenure of this Agreement. The Company agrees to:</p>` +
		`<p><strong>a.</strong> Review the financial information, documents and supporting records submitted by the Client to understand the nature and status of the outstanding unsecured liabilities.</p>` +
		`<p><strong>b.</strong> Provide professional guidance regarding appropriate debt resolution strategies based on the Client’s financial circumstances and the information made available to the Company.</p>` +
		`<p><strong>c.</strong> Assist the Client in communicating with lenders, financial institutions or their authorised representatives whenever such communication is necessary and duly authorised by the Client.</p>` +
		`<p><strong>d.</strong> Prepare and provide drafts of representations, replies, applications, complaints or other communications that may reasonably be required for communication with lenders or other appropriate authorities.</p>` +
		`<p><strong>e.</strong> Provide guidance regarding applicable borrower rights, grievance redressal mechanisms and lawful recovery practices issued by competent authorities from time to time.</p>` +
		`<p><strong>f.</strong> Where reasonably required, assist the Client in addressing instances of recovery-related harassment by guiding the Client regarding appropriate complaint mechanisms before the concerned lender or regulatory authority.</p>` +
		`<p><strong>g.</strong> Keep the Client reasonably informed about significant communications, proposals or settlement offers received from lenders in relation to the accounts covered under this Agreement.</p>` +
		`<p><strong>h.</strong> Maintain confidentiality of the Client’s personal, financial and documentary information, except where disclosure is necessary for providing the agreed consultancy services or where disclosure is required by applicable law.</p>` +
		`<p><strong>i.</strong> Exercise reasonable professional care and diligence while providing consultancy services. However, the Company shall not be responsible for any independent decision, action or omission of any lender or third party.</p>` +
		`<h3>4. OBLIGATIONS OF THE CLIENT</h3>` +
		`<p>The Client agrees and undertakes to:</p>` +
		`<p><strong>a.</strong> Provide complete, accurate and truthful information regarding income, liabilities, assets, outstanding loans and all other relevant financial details required for effective consultancy.</p>` +
		`<p><strong>b.</strong> Provide all documents and information reasonably requested by the Company for assessment of the case and preparation of an appropriate debt resolution strategy.</p>` +
		`<p><strong>c.</strong> Promptly inform the Company about any communication received from lenders, recovery agencies, legal authorities or any other person concerning the accounts covered under this Agreement.</p>` +
		`<p><strong>d.</strong> Immediately notify the Company of any material change in financial circumstances, including employment, income, residence, contact details or any new borrowing undertaken during the term of this Agreement.</p>` +
		`<p><strong>e.</strong> Pay the consultancy fees strictly according to the payment schedule mutually agreed between the Parties. Any delay or failure in payment may result in suspension of consultancy services until the outstanding amount is cleared.</p>` +
		`<p><strong>f.</strong> Fully cooperate with the Company and provide timely responses whenever information, documents, approvals or confirmations are required for carrying out the consultancy services.</p>` +
		`<p><strong>g.</strong> Make all payments only through the Company’s official payment modes as communicated by the Company. The Company shall not be responsible for any payment made to an unauthorised individual, personal bank account or unofficial payment channel.</p>` +
		`<p><strong>h.</strong> Understand that the consultancy services under this Agreement are restricted to the loan accounts specifically listed in <strong>Annexure A</strong> unless otherwise agreed in writing.</p>` +
		`<p><strong>i.</strong> Refrain from providing false, misleading, incomplete or inaccurate information, as the effectiveness of consultancy and negotiation efforts depends upon the correctness of the information furnished by the Client.</p>` +
		`<h3>5. CLIENT ACKNOWLEDGEMENTS</h3>` +
		`<p>The Client expressly understands and agrees that:</p>` +
		`<p><strong>a.</strong> The Company provides consultancy and advisory services only and does not guarantee settlement, waiver, reduction of liability or acceptance of any proposal by any lender.</p>` +
		`<p><strong>b.</strong> Each lender operates according to its own internal policies, procedures and approval mechanisms. Any settlement, restructuring or resolution proposal shall remain solely subject to the discretion and approval of the concerned lender.</p>` +
		`<p><strong>c.</strong> The time required for resolution may vary depending upon the lender, the Client’s financial circumstances, documentation, regulatory requirements and other factors outside the Company’s reasonable control.</p>` +
		`<p><strong>d.</strong> The Company does not promise any specific settlement percentage, resolution timeline or particular outcome. No verbal statement shall be treated as a guarantee unless specifically confirmed in writing by the Company.</p>` +
		`<p><strong>e.</strong> The Client understands that debt resolution or settlement may affect the Client’s credit profile or future borrowing eligibility, which is governed by applicable banking practices and credit information companies. The Company shall not be responsible for such consequences.</p>` +
		`<p><strong>f.</strong> The Company shall not be liable for any action, decision or omission independently taken by any lender, recovery agency or other third party beyond the reasonable control of the Company.</p>` +
		`<p><strong>g.</strong> Litigation before any court or tribunal, unless specifically agreed in writing, does not form part of the consultancy services covered under this Agreement. Any such assistance, if required, shall be discussed and agreed upon separately.</p>` +
		`<p><strong>h.</strong> This Agreement constitutes the complete understanding between the Parties concerning the consultancy services and supersedes all previous discussions, representations or understandings relating to the subject matter of this Agreement.</p>` +
		`<h3>6. COMMUNICATION</h3>` +
		`<p>All communications concerning the services under this Agreement shall be conducted through the Company’s official communication channels, including email, telephone, WhatsApp or any other communication method officially communicated by the Company. The Company’s official working hours are Monday to Friday, 9:00 AM to 6:00 PM.</p>` +
		`<p>The Client agrees to promptly forward or share any communication received from lenders or their representatives relating to the loan accounts covered under this Agreement.</p>` +
		`<h3>7. CONSULTANCY FEES &amp; PAYMENT TERMS</h3>` +
		`<p>The Client agrees to pay the consultancy fees as specified in <strong>Annexure B</strong> of this Agreement.</p>` +
		`<p>The consultancy fee shall be payable against the professional consultancy services provided by the Company and shall be paid on or before the mutually agreed due date.</p>` +
		`<p>All payments shall be made only through the Company’s official bank account or authorised payment gateway. The Company shall not be responsible for any payment made to a personal account or unauthorised person.</p>` +
		`<p>Consultancy fees paid to the Company shall be non-refundable once the agreed services have commenced, except where otherwise specifically agreed in writing by the Company.</p>` +
		`<h3>8. TENURE OF AGREEMENT</h3>` +
		`<p>This Agreement shall remain valid for the period specified in <strong>Annexure B</strong>, unless terminated earlier in accordance with the provisions of this Agreement.</p>` +
		`<p>Any extension or renewal of this Agreement shall be subject to mutual written consent of both Parties.</p>` +
		`<h3>9. TERMINATION</h3>` +
		`<p>Either Party may terminate this Agreement by providing written notice to the other Party.</p>` +
		`<p>The Client may discontinue the services by providing the Company with a minimum of fifteen (15) days’ prior written notice before the next scheduled consultancy fee due date. The Client shall remain responsible for all consultancy fees due up to the effective date of termination, and no refund shall be payable for services already rendered.</p>` +
		`<p>The Company may suspend or terminate this Agreement if the Client:</p>` +
		`<ul><li><p>Fails to pay the agreed consultancy fees within the stipulated period;</p></li><li><p>Provides false, misleading, incomplete or inaccurate information; or</p></li><li><p>Fails to cooperate with the Company or repeatedly breaches the terms and conditions of this Agreement.</p></li></ul>` +
		`<p>Upon termination, the Company shall not be liable to refund any consultancy fees already paid for consultancy services rendered up to the effective date of termination.</p>` +
		`<h3>10. CONFIDENTIALITY</h3>` +
		`<p>The Company shall maintain the confidentiality of all personal, financial and documentary information provided by the Client and shall use such information solely for providing consultancy services under this Agreement or where disclosure is required by applicable law.</p>` +
		`<p>The Client also agrees not to disclose, reproduce, distribute or share any confidential documents, strategies, formats, processes or proprietary material provided by the Company with any third party without prior written consent.</p>` +
		`<h3>11. LIMITATION OF LIABILITY</h3>` +
		`<p>The Company shall provide its consultancy services with reasonable professional skill, care and diligence.</p>` +
		`<p>However, the Company shall not be responsible or liable for any decision, action, omission or outcome arising from any lender, financial institution, recovery agency or other third party.</p>` +
		`<p>Under no circumstances shall the Company’s total liability under this Agreement exceed the consultancy fees actually paid by the Client during the immediately preceding thirty (30) days.</p>` +
		`<h3>12. FORCE MAJEURE</h3>` +
		`<p>Neither Party shall be held responsible for any delay, interruption or failure to perform its obligations under this Agreement due to circumstances beyond its reasonable control, including but not limited to natural disasters, government restrictions, war, strikes, epidemics, system failures, technical disruptions or any other unforeseen event.</p>` +
		`<p>The affected Party shall notify the other Party as soon as reasonably practicable.</p>` +
		`<h3>13. GRIEVANCE REDRESSAL &amp; DISPUTE RESOLUTION</h3>` +
		`<p>The Company is committed to providing professional and timely assistance to its Clients.</p>` +
		`<p>In the event of any grievance, concern or dispute relating to the services provided under this Agreement, the Client shall first communicate the matter to the Company through a written email at:</p>` +
		`<p><strong>Grievance &amp; Escalation Email:</strong> info@settlexpert.com</p>` +
		`<p>The Company shall make reasonable efforts to review and address the grievance at the earliest possible opportunity.</p>` +
		`<p>Both Parties agree to make sincere and reasonable efforts to resolve any dispute amicably through the above grievance mechanism before initiating any legal proceedings.</p>` +
		`<p>Any matter arising out of or relating to this Agreement shall be subject to the exclusive jurisdiction of the competent courts at New Delhi, India.</p>` +
		`<h3>14. DECLARATION &amp; ACCEPTANCE</h3>` +
		`<p>The Client confirms that all information, statements and documents provided to the Company are true, complete and correct to the best of the Client’s knowledge.</p>` +
		`<p>The Client further confirms that they have carefully read and understood the terms and conditions of this Agreement and voluntarily agree to be bound by the same.</p>` +
		`<p>Both Parties acknowledge that this Agreement has been entered into willingly and without any force, coercion or undue influence.</p>` +
		`<p>This Agreement may be executed physically or electronically, including through digital signature, OTP verification or any other electronic method accepted by the Company, and such execution shall be deemed valid and legally binding.</p>` +
		`<p>{{signatureBlock}}</p>` +
		`<p>{{pageBreak}}</p>` +
		`<h2 style="text-align: center;"><u>Annexure A - Client &amp; Lender Information</u></h2>` +
		`<p>{{clientInfoTable}}</p>` +
		`<p>{{lendersTable}}</p>` +
		`<p><em>* Each lender has a unique process and resolution is at the discretion of the lenders</em></p>` +
		`<p>{{pageBreak}}</p>` +
		`<h2 style="text-align: center;"><u>Annexure B</u></h2>` +
		`<p><strong>Client Name:</strong> {{fullName}} &nbsp;&nbsp;&nbsp;&nbsp; <strong>Prepared By:</strong> {{preparedBy}}</p>` +
		`<p><strong>Total Loan:</strong> {{totalOutstanding}} &nbsp;&nbsp;&nbsp;&nbsp; <strong>Monthly Income:</strong> {{monthlyIncome}}</p>` +
		`<p><strong>Agreement Duration:</strong> {{duration}} &nbsp;&nbsp;&nbsp;&nbsp; <strong>Resolution Duration:</strong> {{resolutionDuration}}</p>` +
		`<p><strong>Consultancy Fees:</strong> {{consultingFees}} &nbsp;&nbsp;&nbsp;&nbsp; <strong>Total Fee:</strong> {{totalConsultingFee}}</p>` +
		`<p><em>*This is based on past precedents. Each case is unique and at the discretion of the lenders.</em><br><em>**To get faster resolutions, save as much as possible on monthly basis.</em></p>` +
		`<h3>Consultancy Fee Schedule</h3>` +
		`<p>{{feeScheduleTable}}</p>` +
		`<p>{{pageBreak}}</p>` +
		`<h2 style="text-align: center;"><u>Annexure C - Confirmation of in-hand monthly income</u></h2>` +
		`<p>I, <strong>{{fullName}}</strong> expressly confirm that my monthly in hand income as of <strong>{{executedDate}}</strong> is <strong>{{monthlyIncome}}</strong> per month after deductions.</p>` +
		`<p>I understand that resolution with lenders is a complex process and income is a significant factor. I understand that if I provide factually incorrect income, the same can make my case weaker.</p>` +
		`<p>In case I have provided incorrect income information the First Party is entitled to:</p>` +
		`<ul><li><p>Seek past income proof in coming months based on attested bank statements.</p></li><li><p>Modify the financial proposal suitably in case income is revised.</p></li></ul>` +
		`<hr>` +
		`<h2 style="text-align: center;"><u>Annexure D - Permission Letter to Communicate with Lenders and Collection Agencies</u></h2>` +
		`<p>I, <strong>{{fullName}}</strong> expressly authorize <strong>SettleXpert LLP (Company)</strong>, its agents and representatives to communicate and negotiate with lenders and their collection agencies and to settle the loan amounts on my behalf in discussions with my lenders.</p>` +
		`<p><strong>The Company is entitled to</strong></p>` +
		`<p>Obtain on my behalf, records, debt validations and support for the debts allegedly owed by me. Communicate and negotiate with banks, lenders, financial institutions, licensed collection agencies and all other related entities and individuals relating to my debts.</p>` +
		`<p><strong>Signature:</strong> _________________________</p>` +
		`<p><strong>Place:</strong> {{fullAddress}}</p>` +
		`<p><strong>Executed Date:</strong> {{executedDate}}</p>`

	htmlFooter := `<p style="text-align: center">Email: info@settlexpert.com | Phone: +91 89292 23949 | Website: www.settlexpert.com  •  Page {{page}} of {{totalPages}}</p>`

	pdfBytes, err := buildAgreementPDFBytes(htmlHeader, htmlBody, htmlFooter, req, "Dhruv Consultant")
	if err != nil {
		t.Fatalf("buildAgreementPDFBytes failed: %v", err)
	}
	reCount := regexp.MustCompile(`/Count\s+(\d+)`)
	matches := reCount.FindSubmatch(pdfBytes)
	if len(matches) < 2 {
		t.Fatalf("could not find PDF /Count")
	}
	t.Logf("Generated PDF size=%d bytes, pages=%s", len(pdfBytes), string(matches[1]))
	if string(matches[1]) == "0" {
		t.Fatalf("expected non-zero page count")
	}
}

func TestFeeScheduleDurationOver60DoesNotFallbackTo1(t *testing.T) {
	execDate := time.Date(2026, 1, 15, 0, 0, 0, 0, time.Local)
	req := CreateAgreementRequest{
		LeadID: "65f1a2b3c4d5e6f7a8b9c0d1",
		Personal: AgreementPersonalInput{
			FullName: "Test User",
			Phone:    "9876543210",
		},
		Agreement: AgreementDetailsInput{
			Duration:           72,
			ResolutionDuration: 72,
			ConsultingFees:     5000,
			StartDate:          &execDate,
			ExecutedDate:       &execDate,
		},
	}

	pdfBytes, err := buildAgreementPDFBytes("", `<p>{{feeScheduleTable}}</p>`, "", req, "Tester")
	if err != nil {
		t.Fatalf("buildAgreementPDFBytes failed: %v", err)
	}
	reCount := regexp.MustCompile(`/Count\s+(\d+)`)
	matches := reCount.FindSubmatch(pdfBytes)
	if len(matches) < 2 {
		t.Fatalf("could not find PDF /Count")
	}
	// 72 rows at ~8.6mm each spans multiple pages (not 1 page as a 1-row fallback would)
	if string(matches[1]) == "1" {
		t.Fatalf("expected multi-page PDF for 72-month fee schedule, got 1 page")
	}
}

func TestHTMLNodesWrappingAndTableCellOverflow(t *testing.T) {
	execDate := time.Date(2026, 1, 15, 0, 0, 0, 0, time.Local)
	req := CreateAgreementRequest{
		LeadID: "65f1a2b3c4d5e6f7a8b9c0d1",
		Personal: AgreementPersonalInput{
			FullName:    strings.Repeat("VeryLongClientName ", 6),
			PANNumber:   "ABCDE1234F",
			DOB:         "1990-01-01",
			Phone:       "9876543210",
			Email:       "very.long.email.address.for.testing.cell.wrapping." + strings.Repeat("x", 60) + "@example.com",
			FullAddress: "Line One Address\nLine Two Address\n" + strings.Repeat("UnbreakableWord", 15),
		},
		Lenders: []leadmodels.Lender{
			{
				LenderName:        "Very Long Financial Institution Name That Must Wrap Inside Cell " + strings.Repeat("Bank", 8),
				LoanType:          "Custom Unsecured Personal Line of Credit Facility",
				OutstandingAmount: 250000,
			},
		},
		Agreement: AgreementDetailsInput{
			Duration:           3,
			ResolutionDuration: 6,
			ConsultingFees:     5000,
			StartDate:          &execDate,
			ExecutedDate:       &execDate,
		},
	}

	htmlHeader := `<span>Plain root inline header for <strong>{{fullName}}</strong></span>`
	htmlBody := `Root bare text node with <strong>inline tag</strong> and newline:<br>Address: {{fullAddress}}` +
		`<h4>Heading Four</h4><h5>Heading Five</h5><h6>Heading Six</h6>` +
		`<p>{{clientInfoTable}}</p><p>{{lendersTable}}</p><p>{{signatureBlock}}</p>` +
		`<table><tr><th>Col A</th><th>Col B</th></tr><tr><td>Value 1</td><td>Value 2</td></tr></table>`
	htmlFooter := `<span>Bare inline footer • Page {{page}} of {{totalPages}}</span>`

	pdfBytes, err := buildAgreementPDFBytes(htmlHeader, htmlBody, htmlFooter, req, "Tester")
	if err != nil {
		t.Fatalf("buildAgreementPDFBytes failed: %v", err)
	}
	if len(pdfBytes) < 1000 || string(pdfBytes[:5]) != "%PDF-" {
		t.Fatalf("unexpected PDF output: len=%d", len(pdfBytes))
	}
}

func TestBuildPlaceholderReplacerSinglePass(t *testing.T) {
	replacer := buildPlaceholderReplacer(map[string]string{
		"{{fullName}}": "{{panNumber}}",
		"{{panNumber}}": "ABCDE1234F",
	}, 2)

	got := applyPlaceholders(pdfFontConfig{family: "Inter", unicode: true}, replacer, "Name={{fullName}}, Page={{page}}/{{totalPages}}")
	want := "Name={{panNumber}}, Page=2/{nb}"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestWrapPlainTextAndNewlines(t *testing.T) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 10)

	lines := wrapPlainText(pdf, "Line1\nLine2\n"+strings.Repeat("A", 120), 40)
	if len(lines) < 4 {
		t.Fatalf("expected wrapped lines for newlines + long word, got %d: %v", len(lines), lines)
	}
	if lines[0] != "Line1" || lines[1] != "Line2" {
		t.Fatalf("unexpected initial lines: %v", lines[:2])
	}
}

func TestFormatIndianNumberNegativeRounding(t *testing.T) {
	if got := formatIndianNumber(-1500.6); got != "-1,501" {
		t.Fatalf("expected -1,501, got %s", got)
	}
	if got := formatIndianNumber(-0.4); got != "0" {
		t.Fatalf("expected 0, got %s", got)
	}
}

func TestGeneratePDFHandlerValidationErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/generate-pdf", GeneratePDF)

	cases := []struct {
		name string
		body string
		code int
	}{
		{"missing body", `{}`, http.StatusBadRequest},
		{"invalid hex", `{"leadId":"not-an-object-id"}`, http.StatusBadRequest},
		{"db unavailable", `{"leadId":"65f1a2b3c4d5e6f7a8b9c0d1"}`, http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/generate-pdf", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.code {
				t.Fatalf("expected status %d, got %d (%s)", tc.code, w.Code, w.Body.String())
			}
		})
	}
}

func TestSettleXpertLogoHeaderHTML(t *testing.T) {
	execDate := time.Date(2026, 11, 26, 10, 0, 0, 0, time.Local)
	req := CreateAgreementRequest{
		LeadID: "65f1a2b3c4d5e6f7a8b9c0d1",
		Personal: AgreementPersonalInput{
			FullName: "Test Client",
			Phone:    "9876543210",
		},
		Agreement: AgreementDetailsInput{
			Duration:           3,
			ResolutionDuration: 6,
			ConsultingFees:     5000,
			StartDate:          &execDate,
			ExecutedDate:       &execDate,
		},
	}

	htmlHeader := `<table style="width: 100%; border: none; border-collapse: collapse;">
  <tr>
    <td style="width: 30%; vertical-align: middle; text-align: left;">
      <img src="/logo.png" alt="SettleXpert" style="width: 132px; height: auto;" />
    </td>
    <td style="width: 70%; vertical-align: middle; text-align: right;">
      <div style="font-size: 14px; font-weight: bold; color: #0f172a;">SETTLEXPERT LLP</div>
      <div style="font-size: 10.5px; color: #1e293b;">CB-201, Naraina Vihar, Ring Road, New Delhi, Delhi, India</div>
      <div style="font-size: 10.5px; color: #475569;">Phone: <strong style="color: #0f172a;">+91 89292 23949</strong> &bull; Email: <strong style="color: #0f172a;">info@settlexpert.com</strong></div>
      <div style="font-size: 10.5px; color: #475569;">Website: <strong style="color: #0f172a;">www.settlexpert.com</strong></div>
    </td>
  </tr>
</table>
<hr style="border: 0; border-top: 2px solid #15803d;" />`

	pdfBytes, err := buildAgreementPDFBytes(htmlHeader, `<p>Body content for {{fullName}}</p>`, "", req, "Tester")
	if err != nil {
		t.Fatalf("buildAgreementPDFBytes failed: %v", err)
	}
	if len(pdfBytes) < 1000 || string(pdfBytes[:5]) != "%PDF-" {
		t.Fatalf("unexpected PDF output: len=%d", len(pdfBytes))
	}
}

func TestReferencePDFStyleMatch(t *testing.T) {
	execDate := time.Date(2026, 12, 6, 10, 0, 0, 0, time.Local)
	req := CreateAgreementRequest{
		LeadID: "65f1a2b3c4d5e6f7a8b9c0d1",
		Personal: AgreementPersonalInput{
			FullName:    "Kamlesh Kumar",
			PANNumber:   "34534535345",
			DOB:         "1990-01-01",
			Phone:       "09667760692",
			Email:       "alex20150001969@gmail.com",
			FullAddress: "Naraina Ring Road",
		},
		Lenders: []leadmodels.Lender{
			{LenderName: "HDFC Bank", LoanType: "Personal Loan", OutstandingAmount: 150000},
			{LenderName: "ICICI Bank", LoanType: "Credit Card", OutstandingAmount: 80000},
		},
		Agreement: AgreementDetailsInput{
			Duration:           6,
			ResolutionDuration: 6,
			ConsultingFees:     7500,
			StartDate:          &execDate,
			ExecutedDate:       &execDate,
			MonthlyIncome:      45000,
		},
	}

	htmlHeader := `<table style="width: 100%; border: none; border-collapse: collapse;">
  <tr>
    <td style="width: 30%; vertical-align: middle; text-align: left;">
      <img src="/logo.png" alt="SettleXpert" style="width: 132px; height: auto;" />
    </td>
    <td style="width: 70%; vertical-align: middle; text-align: right;">
      <div style="font-size: 15.5px; font-weight: bold; color: #020617;">SETTLEXPERT LLP</div>
      <div style="font-size: 11.6px; font-weight: bold; color: #1e293b;">CB-201, Naraina Vihar, Ring Road, New Delhi, Delhi, India</div>
      <div style="font-size: 11.6px; color: #334155;">Phone: <strong style="color: #020617;">+91 89292 23949</strong> &bull; Email: <strong style="color: #020617;">info@settlexpert.com</strong></div>
      <div style="font-size: 11.6px; font-weight: bold; color: #334155;">Website: www.settlexpert.com</div>
    </td>
  </tr>
</table>
<hr style="border: 0; border-top: 2px solid #15803d;" />`

	htmlBody := `<h1 style="text-align: center;"><u>CONSULTANCY AGREEMENT</u></h1>` +
		`<p>This Consultancy Agreement (&quot;<strong>Agreement</strong>&quot;) is executed on <strong>{{executedDate}}</strong> between:</p>` +
		`<p><strong>M/s. SettleXpert LLP</strong>, having its registered/operations office at <strong>CB-201, Naraina Vihar, Ring Road, New Delhi, Delhi, India</strong>, hereinafter referred to as the &quot;<strong>First Party</strong>&quot; or the &quot;<strong>Company</strong>&quot;, which expression shall, unless repugnant to the context, include its successors, affiliates and permitted assigns.</p>` +
		`<p><strong>AND</strong></p>` +
		`<p><strong>{{fullName}}</strong>, residing at <strong>{{fullAddress}}</strong>, Date of Birth: <strong>{{dob}}</strong>, Mobile No.: <strong>{{phone}}</strong>, Email ID: <strong>{{email}}</strong>, hereinafter referred to as the &quot;<strong>Second Party</strong>&quot; or the &quot;<strong>Client</strong>&quot;.</p>` +
		`<p>The Company and the Client are hereinafter collectively referred to as the &quot;<strong>Parties</strong>&quot; and individually as a &quot;<strong>Party</strong>&quot;.</p>` +
		`<p><strong>WHEREAS</strong>, the Company is engaged in providing financial consultancy and debt resolution advisory services to individuals experiencing financial hardship and requiring professional assistance in managing their unsecured debt obligations.</p>` +
		`<p><strong>WHEREAS</strong>, the Client has represented that they are presently facing financial constraints and have voluntarily approached the Company seeking professional guidance and consultancy for resolving their outstanding unsecured loan and/or credit obligations.</p>` +
		`<p><strong>WHEREAS</strong>, after discussions regarding the Client’s financial circumstances, the Parties have mutually agreed to enter into this Agreement to define the scope of consultancy services, rights, obligations and responsibilities of both Parties.</p>` +
		`<p><strong>NOW, THEREFORE</strong>, in consideration of the mutual promises and covenants contained herein, the Parties agree as follows:</p>` +
		`<p style="text-align: center;"><strong>NOW THIS AGREEMENT WITNESSETH AS FOLLOWS:</strong></p>` +
		`<h3>1. PURPOSE OF THE AGREEMENT</h3>` +
		`<p>The purpose of this Agreement is to appoint the Company as the Client’s financial consultancy partner for providing advisory, negotiation support and debt resolution consultancy in relation to the debt accounts specifically mentioned in Annexure A.</p>` +
		`<p>The Company shall provide consultancy services based upon the information, documents and financial details provided by the Client. The services under this Agreement are advisory in nature and are intended to assist the Client in communicating with lenders, understanding available options and working towards an amicable resolution of outstanding liabilities.</p>` +
		`<p>The Client acknowledges that the Company does not act as a lender, financial institution, recovery agency or guarantor and shall only provide consultancy and professional assistance within the scope of this Agreement.</p>` +
		`<h3>2. SCOPE OF CONSULTANCY SERVICES</h3>` +
		`<p>Subject to the terms of this Agreement, the Company shall provide consultancy services including, but not limited to:</p>` +
		`<p><strong>a.</strong> Reviewing and assessing the Client’s financial position and outstanding unsecured liabilities.</p>` +
		`<p><strong>b.</strong> Advising the Client regarding possible debt resolution options based on the financial information shared by the Client.</p>` +
		`<p><strong>c.</strong> Assisting the Client in preparing a practical financial strategy for addressing outstanding debts.</p>` +
		`<p><strong>d.</strong> Communicating and negotiating with lenders or their authorised representatives, wherever authorised by the Client.</p>` +
		`<p><strong>e.</strong> Providing guidance regarding applicable banking practices, borrower rights and available grievance redressal mechanisms.</p>` +
		`<p><strong>f.</strong> Assisting the Client in drafting representations, replies, requests and other communications intended for lenders or authorised recovery agencies.</p>` +
		`<p><strong>g.</strong> Providing reasonable guidance where the Client experiences recovery-related harassment or communication inconsistent with applicable regulatory guidelines.</p>` +
		`<p><strong>h.</strong> Keeping the Client informed regarding significant communications or settlement proposals received from lenders relating to the accounts covered under this Agreement.</p>` +
		`<p>The services provided under this Agreement shall be limited to the lenders specifically mentioned in Annexure A unless otherwise agreed in writing between the Parties.</p>` +
		`<h3>3. OBLIGATIONS OF THE COMPANY</h3>` +
		`<p>The Company shall make reasonable efforts to provide professional financial consultancy services throughout the tenure of this Agreement. The Company agrees to:</p>` +
		`<p><strong>a.</strong> Review the financial information and supporting documents provided by the Client to understand the nature of the outstanding unsecured liabilities.</p>` +
		`<p><strong>b.</strong> Provide professional guidance regarding debt resolution strategies based on the Client’s financial condition and the information made available by the Client.</p>` +
		`<p><strong>c.</strong> Assist the Client in communicating with lenders, financial institutions or their authorised representatives wherever such communication is required and duly authorised by the Client.</p>` +
		`<p><strong>d.</strong> Prepare and provide drafts of representations, replies, applications, complaints or other communications that may be required for interaction with lenders or other appropriate authorities.</p>` +
		`<p><strong>e.</strong> Guide the Client regarding applicable borrower rights, regulatory grievance mechanisms and lawful recovery practices issued by competent authorities from time to time.</p>` +
		`<p><strong>f.</strong> Where required, assist the Client in addressing instances of recovery-related harassment by suggesting appropriate complaint mechanisms before the concerned lender or regulatory authority.</p>` +
		`<p><strong>g.</strong> Keep the Client informed of any significant communication, proposal or settlement offer received from the lenders relating to the accounts covered under this Agreement.</p>` +
		`<p><strong>h.</strong> Maintain the confidentiality of the Client’s personal and financial information except where disclosure is necessary for providing the agreed consultancy services or where disclosure is required by law.</p>` +
		`<p><strong>i.</strong> Exercise reasonable professional care while providing consultancy services. However, the Company shall not be responsible for any independent decision taken by the lender or any third party.</p>` +
		`<h3>4. OBLIGATIONS OF THE CLIENT</h3>` +
		`<p>The Client agrees and undertakes to:</p>` +
		`<p><strong>a.</strong> Provide complete, true and accurate information regarding income, liabilities, assets, outstanding loans and all other relevant financial details required for effective consultancy.</p>` +
		`<p><strong>b.</strong> Submit all documents and information reasonably requested by the Company for evaluation of the case and preparation of an appropriate debt resolution strategy.</p>` +
		`<p><strong>c.</strong> Promptly inform the Company of any communication received from lenders, recovery agencies, legal authorities or any other person relating to the accounts covered under this Agreement.</p>` +
		`<p><strong>d.</strong> Immediately notify the Company of any significant change in financial circumstances including employment, income, residence, contact details or any new borrowing undertaken during the term of this Agreement.</p>` +
		`<p><strong>e.</strong> Pay the consultancy fees strictly in accordance with the payment schedule agreed between the Parties. Delay or non-payment may result in suspension of consultancy services until outstanding dues are cleared.</p>` +
		`<p><strong>f.</strong> Cooperate with the Company and provide timely responses whenever information, documents or approvals are required for carrying out the consultancy services.</p>` +
		`<p><strong>g.</strong> Make all payments only through the Company’s official payment modes as communicated by the Company. The Company shall not be responsible for any payment made to any unauthorised individual, personal bank account or unofficial payment channel.</p>` +
		`<p><strong>h.</strong> Understand that the consultancy services under this Agreement are limited only to the loan accounts specifically mentioned in Annexure A unless otherwise agreed in writing.</p>` +
		`<p><strong>i.</strong> Refrain from providing false, misleading or incomplete information, as the quality of consultancy and negotiations depends upon the correctness of the information furnished by the Client.</p>` +
		`<h3>5. CLIENT ACKNOWLEDGEMENTS</h3>` +
		`<p>The Client expressly understands and agrees that:</p>` +
		`<p><strong>a.</strong> The Company is engaged in providing consultancy and advisory services only and does not guarantee settlement, waiver, reduction of liability or acceptance of any proposal by any lender.</p>` +
		`<p><strong>b.</strong> Every lender follows its own internal policies and procedures. Any settlement, restructuring or resolution proposal shall remain solely at the discretion of the concerned lender.</p>` +
		`<p><strong>c.</strong> The time required for resolution may vary depending upon the lender, the Client’s financial circumstances, regulatory requirements and various other factors beyond the Company’s control.</p>` +
		`<p><strong>d.</strong> The Company does not promise any specific settlement percentage, time period or outcome, and no verbal assurance shall be treated as a guarantee unless specifically recorded in writing by the Company.</p>` +
		`<p><strong>e.</strong> The Client understands that any debt resolution or settlement may have an impact on the Client’s credit profile or future borrowing eligibility, which is governed by applicable banking practices and credit information companies. The Company shall not be responsible for any such consequence.</p>` +
		`<p><strong>f.</strong> The Company shall not be liable for any action independently taken by any lender, recovery agency or third party that is beyond the reasonable control of the Company.</p>` +
		`<p><strong>g.</strong> Litigation before any court or tribunal, unless specifically agreed in writing, does not form part of the consultancy services under this Agreement. Any such assistance, if required, shall be mutually discussed separately.</p>` +
		`<p><strong>h.</strong> This Agreement represents the complete understanding between the Parties with respect to the consultancy services and supersedes all prior discussions, representations or understandings relating to the subject matter herein.</p>` +
		`<h3>6. COMMUNICATION</h3>` +
		`<p>All communications relating to the services under this Agreement shall be made through the Company’s official communication channels, including email, telephone, WhatsApp or any other mode communicated by the Company.</p>` +
		`<p>The Client agrees to promptly share any communication received from lenders or their representatives relating to the loan accounts covered under this Agreement.</p>` +
		`<h3>7. CONSULTANCY FEES &amp; PAYMENT TERMS</h3>` +
		`<p>The Client agrees to pay the consultancy fees as mentioned in Annexure B &amp; C of this Agreement.</p>` +
		`<p>The consultancy fee is payable for the professional services rendered by the Company and shall be paid on or before the agreed due date.</p>` +
		`<p>All payments shall be made only through the Company’s official bank account or authorised payment gateway. The Company shall not be responsible for payments made to any personal account or unauthorised person.</p>` +
		`<p>The consultancy fees paid are non-refundable once the services have commenced, except where otherwise agreed in writing by the Company.</p>` +
		`<h3>8. TENURE OF AGREEMENT</h3>` +
		`<p>This Agreement shall remain valid for the period mentioned in Annexure B, unless terminated earlier in accordance with this Agreement.</p>` +
		`<p>Any extension or renewal shall be mutually agreed upon by both Parties.</p>` +
		`<h3>9. TERMINATION</h3>` +
		`<p>Either Party may terminate this Agreement by giving written notice to the other Party.</p>` +
		`<p>The Client may discontinue the services by providing the Company with a minimum of fifteen (15) days’ prior written notice before the next scheduled consultancy fee due date. The Client shall remain liable to pay all consultancy fees due up to the effective date of termination, and no refund shall be payable for services already rendered.</p>` +
		`<p>The Company may suspend or terminate this Agreement if the Client:</p>` +
		`<ul><li><p>Fails to pay the agreed consultancy fees within the stipulated time;</p></li><li><p>Provides false, misleading or incomplete information; or</p></li><li><p>Fails to cooperate or repeatedly breaches the terms of this Agreement.</p></li></ul>` +
		`<p>Upon termination, the Company shall not be liable to refund any consultancy fees already paid for consultancy services rendered up to the effective date of termination.</p>` +
		`<h3>10. CONFIDENTIALITY</h3>` +
		`<p>The Company shall maintain the confidentiality of all personal and financial information provided by the Client and shall use such information only for the purpose of providing consultancy services under this Agreement or where disclosure is required by applicable law.</p>` +
		`<p>The Client also agrees not to disclose any confidential documents, strategies, formats or proprietary material provided by the Company to any third party without prior written consent.</p>` +
		`<h3>11. LIMITATION OF LIABILITY</h3>` +
		`<p>The Company shall provide its consultancy services with reasonable skill, care and professional diligence.</p>` +
		`<p>However, the Company shall not be liable for any decision, action or omission of any lender, financial institution, recovery agency or any third party.</p>` +
		`<p>Under no circumstances shall the Company’s total liability under this Agreement exceed the consultancy fees paid by the Client during the immediately preceding thirty (30) days.</p>` +
		`<h3>12. FORCE MAJEURE</h3>` +
		`<p>Neither Party shall be held responsible for any delay or failure in performing its obligations under this Agreement due to circumstances beyond its reasonable control, including but not limited to natural disasters, government restrictions, war, strikes, epidemics, system failures or any other unforeseen event.</p>` +
		`<p>The affected Party shall notify the other Party as soon as reasonably possible.</p>` +
		`<h3>13. GRIEVANCE REDRESSAL &amp; DISPUTE RESOLUTION</h3>` +
		`<p>The Company is committed to providing prompt and professional assistance to its Clients.</p>` +
		`<p>In the event of any grievance, concern or dispute relating to the services provided under this Agreement, the Client shall first communicate the matter to the Company by sending a written email to:</p>` +
		`<p><strong>Grievance &amp; Escalation Email:</strong></p>` +
		`<p style="font-size: 17.5px;"><strong style="color: #047857;">info@settlexpert.com</strong></p>` +
		`<p>The Company shall make reasonable efforts to review and resolve the grievance at the earliest.</p>` +
		`<p>Both Parties agree to make sincere efforts to resolve any dispute amicably through the above grievance mechanism before initiating any legal proceedings. Any matter arising out of or relating to this Agreement shall be subject to the exclusive jurisdiction of the competent courts at New Delhi, India.</p>` +
		`<h3>14. DECLARATION &amp; ACCEPTANCE</h3>` +
		`<p>The Client confirms that all information and documents provided to the Company are true and correct to the best of their knowledge.</p>` +
		`<p>The Client further confirms that they have carefully read and understood the terms and conditions of this Agreement and voluntarily agree to be bound by the same.</p>` +
		`<p>Both Parties acknowledge that this Agreement has been entered into willingly and without any force, coercion or undue influence.</p>` +
		`<p>This Agreement may be executed physically or electronically, including through digital signature, OTP verification or any other electronic method accepted by the Company, and such execution shall be deemed valid and legally binding.</p>` +
		`<p>{{signatureBlock}}</p>` +
		`<p>{{pageBreak}}</p>` +
		`<h2 style="text-align: center;"><u>Annexure A - Client &amp; Lender Information</u></h2>` +
		`<p>{{clientInfoTable}}</p>` +
		`<p>{{lendersTable}}</p>` +
		`<p style="font-size: 11.6px; color: #475569;"><em>* Each lender has a unique process and resolution is at the discretion of the lenders</em></p>` +
		`<p>{{pageBreak}}</p>` +
		`<h2 style="text-align: center;"><u>Annexure B</u></h2>` +
		`<table style="width: 100%; border: none; border-collapse: collapse;">
  <tr>
    <td style="width: 50%;"><strong>Client Name:</strong> &nbsp;<strong>{{fullName}}</strong></td>
    <td style="width: 50%;"><strong>Prepared By:</strong> &nbsp;<strong>{{preparedBy}}</strong></td>
  </tr>
  <tr>
    <td style="width: 50%;"><strong>Total Loan:</strong> &nbsp;<strong>{{totalOutstanding}}</strong></td>
    <td style="width: 50%;"><strong>Monthly Income:</strong> &nbsp;<strong>{{monthlyIncome}}</strong></td>
  </tr>
  <tr>
    <td style="width: 50%;"><strong>Agreement Duration:</strong> &nbsp;<strong>{{duration}}</strong></td>
    <td style="width: 50%;"></td>
  </tr>
  <tr>
    <td style="width: 50%;"><strong>Consultancy Fees:</strong> &nbsp;<strong>{{consultingFees}}</strong></td>
    <td style="width: 50%;"><strong>Resolution Duration:</strong> &nbsp;<strong>{{resolutionDuration}}</strong></td>
  </tr>
</table>` +
		`<p style="font-size: 12px; color: #475569;">*This is based on past precedents. Each case is unique and at the discretion of the lenders.<br>**To get faster resolutions, save as much as possible on monthly basis.</p>` +
		`<h4>Consultancy Fee Schedule</h4>` +
		`<p>{{feeScheduleTable}}</p>` +
		`<p>{{pageBreak}}</p>` +
		`<h3 style="text-align: center;"><u>Annexure C - Confirmation of in-hand monthly income</u></h3>` +
		`<p style="font-size: 15.5px;">I, <strong>{{fullName}}</strong> expressly confirm that my monthly in hand income as of <strong>{{executedDate}}</strong> is <strong>{{monthlyIncome}}</strong> per month after deductions.</p>` +
		`<p style="font-size: 15.5px;">I understand that resolution with lenders is a complex process and income is a significant factor. I understand that if I provide factually incorrect income, the same can make my case weaker.</p>` +
		`<p style="font-size: 15.5px;">In case I have provided incorrect income information the First Party is entitled to:</p>` +
		`<ul><li><p style="font-size: 15.5px;">Seek past income proof in coming months based on attested bank statements.</p></li><li><p style="font-size: 15.5px;">Modify the financial proposal suitably in case income is revised.</p></li></ul>` +
		`<hr>` +
		`<h3 style="text-align: center; font-size: 16.5px;"><u>Annexure D - Permission Letter to Communicate with Lenders and Collection Agencies</u></h3>` +
		`<p style="font-size: 15.5px;">I, <strong>{{fullName}}</strong> expressly authorize <strong>SettleXpert LLP (Company)</strong>, its agents and representatives to communicate and negotiate with lenders and their collection agencies and to settle the loan amounts on my behalf in discussions with my lenders.</p>` +
		`<p style="font-size: 15.5px;"><strong>The Company is entitled to</strong></p>` +
		`<p style="font-size: 15.5px;">Obtain on my behalf, records, debt validations and support for the debts allegedly owed by me. Communicate and negotiate with banks, lenders, financial institutions, licensed collection agencies and all other related entities and individuals relating to my debts.</p>` +
		`<p style="font-size: 15.5px;"><strong>Signature:</strong> _________________________</p>` +
		`<p style="font-size: 15.5px;"><strong>Date:</strong> {{executedDate}}</p>` +
		`<table style="width: 100%; border: none; border-collapse: collapse;">
  <tr>
    <td style="width: 50%; text-align: left; font-size: 14.5px;"><strong>Place:</strong> {{fullAddress}}</td>
    <td style="width: 50%; text-align: right; font-size: 14.5px;"><strong>Executed Date:</strong> {{executedDate}}</td>
  </tr>
</table>`

	htmlFooter := `<hr style="border: 0; border-top: 1px solid #cbd5e1;" /><p style="text-align: center;">Email: info@settlexpert.com | Phone: +91 89292 23949 | Website: www.settlexpert.com &nbsp;&bull;&nbsp; Page {{page}} of {{totalPages}}</p>`

	pdfBytes, err := buildAgreementPDFBytes(htmlHeader, htmlBody, htmlFooter, req, "Dhruv Consultant")
	if err != nil {
		t.Fatalf("buildAgreementPDFBytes failed: %v", err)
	}

	reCount := regexp.MustCompile(`/Count\s+(\d+)`)
	matches := reCount.FindSubmatch(pdfBytes)
	if len(matches) < 2 {
		t.Fatalf("could not find PDF /Count")
	}
	t.Logf("Generated reference match PDF size=%d bytes, pages=%s", len(pdfBytes), string(matches[1]))
	if string(matches[1]) != "11" {
		t.Fatalf("expected 11 pages, got %s", string(matches[1]))
	}
}
