package mailtx

import (
	"fmt"
	configEnv "new-born-baby-backend/config/env"
	"strings"
)

type RequestSendMailTemplateDefualtModel struct {
	TemplateType string `json:"template_type"` // case otp

	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Link      string `json:"link"`

	SubjectEmail    string `json:"subject_email"`
	ReceiverEmail   string `json:"receiver_email"`
	TitleEmail      string `json:"title_email"`
	HeaderEmail     string `json:"header_email"`
	DescEmail       string `json:"desc_email"`
	DescBoxEmail    string `json:"desc_box_email"`
	DescFooterEmail string `json:"desc_footer_email"`

	OTP     string `json:"otp"`
	RefCode string `json:"ref_code"`
}

func SendMailTemplateDefualt(data RequestSendMailTemplateDefualtModel) {
	// Send Email
	go func() {
		contentEmail := ""
		if strings.ToLower(data.TemplateType) == "case" {
			contentEmail = TemplateEmailCase()
		} else if strings.ToLower(data.TemplateType) == "otp" {
			contentEmail = TemplateEmailOTP()
		}

		subjectEmail := data.SubjectEmail
		receiverEmails := []string{data.ReceiverEmail}
		senderEmail := configEnv.GetCfg().Mail.FormEmail
		smtpHost := configEnv.GetCfg().Mail.Host

		// TemplateType case
		contentEmail = strings.ReplaceAll(contentEmail, "{{FIRSTNAME}}", data.FirstName)
		contentEmail = strings.ReplaceAll(contentEmail, "{{LASTNAME}}", data.LastName)
		contentEmail = strings.ReplaceAll(contentEmail, "{{LINK}}", data.Link)

		contentEmail = strings.ReplaceAll(contentEmail, "{{TITLE}}", data.TitleEmail)
		contentEmail = strings.ReplaceAll(contentEmail, "{{HEADER}}", data.HeaderEmail)
		contentEmail = strings.ReplaceAll(contentEmail, "{{CONTENT_DESCRIPTION}}", data.DescEmail)
		contentEmail = strings.ReplaceAll(contentEmail, "{{CONTENT_DESCRIPTION_BOX}}", data.DescBoxEmail)
		contentEmail = strings.ReplaceAll(contentEmail, "{{CONTENT_DESCRIPTION_FOOTER}}", data.DescFooterEmail)

		// TemplateType otp
		contentEmail = strings.ReplaceAll(contentEmail, "{{OTP}}", data.OTP)
		contentEmail = strings.ReplaceAll(contentEmail, "{{REF_CODE}}", data.RefCode)

		err := SendMailByTemplate(receiverEmails, senderEmail, contentEmail, subjectEmail, "", "", smtpHost)
		if err != nil {
			fmt.Println("Failed to send email, ", data.ReceiverEmail)
		}
	}()
}
