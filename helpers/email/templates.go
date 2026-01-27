package mailtx

func TemplateEmailContent() string {
	return `
	<!DOCTYPE html>
	<html lang="th">
		<head>
			<meta charset="UTF-8">
			<title>{{TITLE}}</title>
			<style>
				body {
					margin: 0;
					padding: 0;
					background-color: #f4f6f9;
					font-family: Arial, Helvetica, sans-serif;
				}

				.container {
					width: 100%;
					padding: 40px 0;
					background-color: #f4f6f9;
				}

				.email-card {
					max-width: 650px;
					margin: auto;
					background-color: #ffffff;
					border-radius: 12px;
					overflow: hidden;
					box-shadow: 0 8px 24px rgba(0, 0, 0, 0.05);
				}

				.header {
					background: linear-gradient(135deg, #0f172a, #1e3a8a);
					color: #ffffff;
					padding: 28px 32px;
					text-align: center;
				}

				.header h1 {
					margin: 0;
					font-size: 26px;
					letter-spacing: 0.5px;
				}

				.content {
					padding: 32px;
					color: #334155;
					line-height: 1.8;
					font-size: 15px;
				}

				.content p {
					margin: 0 0 16px;
				}

				.info-box {
					background-color: #f8fafc;
					border-left: 4px solid #2563eb;
					padding: 16px 20px;
					margin: 24px 0;
					border-radius: 8px;
				}

				.info-box strong {
					color: #1e40af;
				}

				.footer {
					background-color: #f1f5f9;
					text-align: center;
					padding: 20px;
					font-size: 13px;
					color: #64748b;
				}

				.footer p {
					margin: 6px 0;
				}

				.password-bg {
					background-color:#ff0000;
					color:#ff0000;
					padding:8px 14px;
					display:inline-block;
					font-size:14px;
					letter-spacing:0.5px;
				}
			</style>
		</head>

		<body>
			<div class="container">
				<div class="email-card">

				<!-- Header -->
				<div class="header">
					<h1>{{HEADER}}</h1>
			</div>

			<!-- Content -->
			<div class="content">
				<p>เรียน คุณผู้ใช้งาน</p>

				<p>
				{{CONTENT_DESCRIPTION}}
				</p>

				<div class="info-box">
				{{CONTENT_DESCRIPTION_BOX}}
				</div>

				<p>
				{{CONTENT_DESCRIPTION_FOOTER}}
				</p>

				<p>
				ขอขอบพระคุณที่ให้ความร่วมมือ<br>
				ทีมผู้ดูแลระบบ
				</p>
			</div>

			<!-- Footer -->
			<div class="footer">
				<p>อีเมลฉบับนี้เป็นการแจ้งเตือนจากระบบอัตโนมัติ กรุณาอย่าตอบกลับ</p>
			</div>

			</div>
		</div>
	</body>
	</html>
	`
}
