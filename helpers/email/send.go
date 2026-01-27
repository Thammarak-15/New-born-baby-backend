package mailtx

import (
	"fmt"
	"strings"
	configEnv "new-born-baby-backend/config/env"
)

type RequestSendMailTemplateDefualtModel struct {
	SubjectEmail    string `json:"subject_email"`
	ReceiverEmail   string `json:"receiver_email"`
	TitleEmail      string `json:"title_email"`
	HeaderEmail     string `json:"header_email"`
	DescEmail       string `json:"desc_email"`
	DescBoxEmail    string `json:"desc_box_email"`
	DescFooterEmail string `json:"desc_footer_email"`
}

func SendMailTemplateDefualt(data RequestSendMailTemplateDefualtModel) {
	// Send Email
	go func() {
		contentEmail := TemplateEmailContent()
		subjectEmail := data.SubjectEmail
		receiverEmails := []string{data.ReceiverEmail}
		senderEmail := configEnv.GetCfg().Mail.FormEmail
		smtpHost := configEnv.GetCfg().Mail.Host

		contentEmail = strings.ReplaceAll(contentEmail, "{{TITLE}}", data.TitleEmail)
		contentEmail = strings.ReplaceAll(contentEmail, "{{HEADER}}", data.HeaderEmail)
		contentEmail = strings.ReplaceAll(contentEmail, "{{CONTENT_DESCRIPTION}}", data.DescEmail)
		contentEmail = strings.ReplaceAll(contentEmail, "{{CONTENT_DESCRIPTION_BOX}}", data.DescBoxEmail)
		contentEmail = strings.ReplaceAll(contentEmail, "{{CONTENT_DESCRIPTION_FOOTER}}", data.DescFooterEmail)

		err := SendMailByTemplate(receiverEmails, senderEmail, contentEmail, subjectEmail, "", "", smtpHost)
		if err != nil {
			fmt.Println("Failed to send email, ", data.ReceiverEmail)
		}
	}()
}
