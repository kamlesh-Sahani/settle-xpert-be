package controllers

import (
	"regexp"
	"testing"
	"time"

	leadmodels "lead-crm/backend/internal/lead/models"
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
			FullAddress: "17/A, Ram Ratan Bose Lane, Kolkata, West Bengal - 700004",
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

	htmlBody := `<h2 style="text-align: center"><u>CONSULTANCY AGREEMENT</u></h2><p>Executed on <strong>{{executedDate}}</strong> for <em>{{fullName}}</em>.</p><ul><li>First bullet</li><li>Second <strong>bold</strong> bullet</li></ul><ol><li>Numbered item</li></ol><hr><blockquote>Important quote</blockquote><p>{{signatureBlock}}</p><p>{{pageBreak}}</p><h2 style="text-align: center"><u>Annexure A</u></h2><p>{{clientInfoTable}}</p><p>{{lendersTable}}</p><p>{{pageBreak}}</p><h2 style="text-align: center"><u>Annexure B</u></h2><p>{{feeScheduleTable}}</p>`
	htmlFooter := `<p style="text-align: center">Email: info@settlexpert.com | Phone: +91 89292 23949 | Website: www.settlexpert.com  •  Page {{page}} of {{totalPages}}</p>`

	pdfBytes, err := buildAgreementPDFBytes(htmlBody, htmlFooter, req, "Dhruv Consultant")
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

	pdfBytes, err := buildAgreementPDFBytes(htmlBody, htmlFooter, req, "Dhruv Consultant")
	if err != nil {
		t.Fatalf("buildAgreementPDFBytes failed: %v", err)
	}
	reCount := regexp.MustCompile(`/Count\s+(\d+)`)
	matches := reCount.FindSubmatch(pdfBytes)
	if len(matches) < 2 {
		t.Fatalf("could not find PDF /Count")
	}
	t.Logf("Generated PDF size=%d bytes, pages=%s", len(pdfBytes), string(matches[1]))
	if string(matches[1]) != "11" {
		t.Fatalf("expected 11 pages, got %s", string(matches[1]))
	}
}
