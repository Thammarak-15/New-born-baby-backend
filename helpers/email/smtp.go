package mailtx

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime/quotedprintable"
	"net/smtp"
	"os"
	"strings"
	configEnv "new-born-baby-backend/config/env"
)

func Send(toEmail, subject, msg string) error {
	auth := smtp.PlainAuth("", configEnv.GetCfg().Mail.FormEmail, configEnv.GetCfg().Mail.PassEmail, configEnv.GetCfg().Mail.HostEmail)
	msg = strings.ReplaceAll(msg, "{{FromMail}}", configEnv.GetCfg().Mail.FormEmail)
	return smtp.SendMail(configEnv.GetCfg().Mail.Host, auth, configEnv.GetCfg().Mail.FormEmail, []string{toEmail}, []byte(msg))
}

func MultiSend(toEmail []string, subject, msg string) error {
	return smtp.SendMail(configEnv.GetCfg().Mail.Host, nil, configEnv.GetCfg().Mail.FormEmail, toEmail, []byte(msg))
}

func SendMailByTemplate(receiverEmails []string, senderEmail, contentEmail, subjectEmail, filename, pathFile, smtpHost string) error {
	// MIME boundary
	boundary := "my-boundary-001"

	// สร้าง Header ของเมล
	header := make(map[string]string)
	header["From"] = configEnv.GetCfg().Mail.FormEmail
	header["To"] = strings.Join(receiverEmails, ", ")
	header["Subject"] = subjectEmail
	header["MIME-Version"] = "1.0"
	header["Content-Type"] = fmt.Sprintf(`multipart/mixed; boundary="%s"`, boundary)

	var msg bytes.Buffer
	for k, v := range header {
		msg.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	msg.WriteString("\r\n")

	// ส่วนของเนื้อหา (HTML)
	msg.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	msg.WriteString(`Content-Type: text/html; charset="utf-8"` + "\r\n")
	msg.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")

	qp := quotedprintable.NewWriter(&msg)
	qp.Write([]byte(contentEmail))
	qp.Close()
	msg.WriteString("\r\n")

	// แนบไฟล์ (ถ้ามี)
	if filename != "" && pathFile != "" {
		file, err := os.Open(pathFile)
		if err != nil {
			return fmt.Errorf("cannot open file: %v", err)
		}
		defer file.Close()

		fileBytes, err := io.ReadAll(file)
		if err != nil {
			return fmt.Errorf("cannot read file: %v", err)
		}

		msg.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		msg.WriteString(fmt.Sprintf(`Content-Type: application/octet-stream; name="%s"`+"\r\n", filename))
		msg.WriteString("Content-Transfer-Encoding: base64\r\n")
		msg.WriteString(fmt.Sprintf(`Content-Disposition: attachment; filename="%s"`+"\r\n\r\n", filename))

		b := make([]byte, base64.StdEncoding.EncodedLen(len(fileBytes)))
		base64.StdEncoding.Encode(b, fileBytes)
		msg.Write(b)
		msg.WriteString("\r\n")
	}

	msg.WriteString(fmt.Sprintf("--%s--", boundary))

	// // ส่งอีเมล
	// ของบริษัท
	// err := smtp.SendMail(configEnv.GetCfg().Mail.Host, nil, configEnv.GetCfg().Mail.FormEmail, receiverEmails, msg.Bytes())
	// if err != nil {
	// 	return fmt.Errorf("send mail failed: %v", err)
	// }

	// smtp
	auth := smtp.PlainAuth("", configEnv.GetCfg().Mail.FormEmail, configEnv.GetCfg().Mail.PassEmail, configEnv.GetCfg().Mail.HostEmail)
	err := smtp.SendMail(configEnv.GetCfg().Mail.Host, auth, configEnv.GetCfg().Mail.FormEmail, receiverEmails, msg.Bytes())
	if err != nil {
		return fmt.Errorf("send mail failed: %v", err)
	}

	return nil
}
