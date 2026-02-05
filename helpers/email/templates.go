package mailtx

func TemplateEmailCase() string {
	return `
	<!DOCTYPE html>
	<html>
		<head>
		<meta charset="UTF-8">
		<title>แจ้งเตือนอัปโหลดรูปภาพสำเร็จ</title>
		</head>

		<body style="margin:0;padding:0;background:#f4f6f8;font-family:Arial,Helvetica,sans-serif;">

			<!-- Logo -->
			<table width="100%" cellpadding="0" cellspacing="0" style="padding:30px 0;">
				<tr>
					<td align="center">
						<img src="https://pyt-storage.sgp1.cdn.digitaloceanspaces.com/wp-content/uploads/2023/04/pyt_logo.svg"
						style="width:220px;display:block;" alt="Phyathai Hospital">
					</td>
				</tr>
			</table>

			<!-- Main Content -->
			<table width="100%" cellpadding="0" cellspacing="0">
				<tr>
					<td align="center">

						<table width="600" cellpadding="0" cellspacing="0" style="background:#ffffff;border-radius:10px;overflow:hidden;box-shadow:0 4px 12px rgba(0,0,0,0.05);">

							<!-- Content -->
							<tr>
								<td style="padding:30px;color:#333333;font-size:15px;line-height:1.7;">
									<p style="font-weight:bold;">เรียนคุณแม่ {{FIRSTNAME}} {{LASTNAME}}</p>

									<p>
										โรงพยาบาลพญาไทขอร่วมแสดงความยินดีกับสมาชิกใหม่ของครอบครัวท่านขณะนี้เจ้าหน้าที่พยาบาลได้ดำเนินการอัปโหลดรูปภาพแรกเกิดของลูกน้อยเข้าสู่ระบบเรียบร้อยแล้ว
									</p>

									<p>
										ท่านสามารถเข้าชมและดาวน์โหลดรูปภาพเพื่อเก็บเป็นความทรงจำได้ผ่านลิงก์ด้านล่างนี้:
									</p>

									<p style="word-break:break-all;">
										<a href="{{LINK}}" style="color:#0a7cff;text-decoration:none;font-weight:bold;">
											คลิกเพื่อดูรูปภาพลูกน้อย
										</a>
									</p>

									<hr style="border:none;border-top:1px solid #e5e7eb;margin:25px 0;">

									<p style="font-weight:bold;">ขั้นตอนการเข้าใช้งานเพื่อความปลอดภัยของข้อมูลส่วนบุคคล:</p>

										<ol style="padding-left:18px;">
											<li>คลิกที่ลิงก์ด้านบนเพื่อไปยังหน้ายืนยันตัวตน</li>
											<li>กรอก วัน/เดือน/ปี เกิดของลูกน้อย เพื่อยืนยันตัวตน</li>
											<li>ท่านจะสามารถรับชมและบันทึกรูปภาพได้ทันทีผ่านโทรศัพท์มือถือ</li>
										</ol>

										<hr style="border:none;border-top:1px solid #e5e7eb;margin:25px 0;">

									<p style="font-weight:bold;">ข้อพึงระวัง:</p>

									<ol style="padding-left:18px;">
										<li>เพื่อความเป็นส่วนตัวและความปลอดภัยตามกฎหมาย PDPA กรุณาอย่าส่งต่อลิงก์นี้ให้ผู้อื่นและควรเก็บรักษาข้อมูลส่วนตัวของท่านไว้เป็นความลับ</li>
										<li>หากมีข้อสงสัยหรือพบปัญหาในการเข้าใช้งาน กรุณาติดต่อ Phyatai Contact Center โทร. 02-165-5555</li>
									</ol>

									<p style="margin-top:25px;">
										<eiei style="font-weight:bold;">ขอแสดงความนับถือ</eiei>
										<br>
										ทีมงานโรงพยาบาลพญาไท
									</p>	
								</td>
							</tr>

							<!-- Footer -->
							<tr>
								<td style="background:#f9fafb;padding:15px;text-align:center;color:#999;font-size:12px;">
									© Phyathai Hospital
								</td>
							</tr>

						</table>
					</td>
				</tr>
			</table>
		</body>
	</html>
	`
}

func TemplateEmailOTP() string {
	return `
	<!DOCTYPE html>
	<html>
		<head>
			<meta charset="UTF-8">
			<title>Your OTP Code</title>
		</head>

		<body style="margin:0;padding:0;background:#f4f6f8;font-family:Arial,Helvetica,sans-serif;">

			<!-- Logo -->
			<table width="100%" cellpadding="0" cellspacing="0" style="padding:30px 0;">
				<tr>
					<td align="center">
						<img src="https://pyt-storage.sgp1.cdn.digitaloceanspaces.com/wp-content/uploads/2023/04/pyt_logo.svg" style="width:220px;display:block;" alt="Phyathai Hospital">
					</td>
				</tr>
			</table>

			<table width="100%" cellpadding="0" cellspacing="0" style="background:#f4f6f8;">
				<tr>
					<td align="center">

						<table width="600" cellpadding="0" cellspacing="0"
						style="background:#ffffff;border-radius:14px;box-shadow:0 6px 18px rgba(0,0,0,0.06);overflow:hidden;">

							<!-- Header 
							<tr>
								<td style="padding:30px;text-align:center;">
								<img src="https://via.placeholder.com/180x60?text=YOUR+LOGO"
									style="max-width:180px;display:block;margin:auto;">
								</td>
							</tr> -->

							<!-- Content -->
							<tr>
								<td style="padding:30px;color:#333;font-size:15px;line-height:1.7;text-align:center;">
									<p style="font-size:18px;font-weight:bold;margin-bottom:10px;">
										ยืนยันตัวตนของคุณ
									</p>

									<p>
										รหัสสำหรับเข้าสู่ระบบ กรุณาใช้รหัส OTP ด้านล่างเพื่อดำเนินการต่อ
									</p>

									<!-- OTP Box -->
									<div style="display:inline-block; margin:25px 0; padding:18px 40px; background:#f0f7ff; border:1px solid #d6e6ff; border-radius:12px; font-size:32px; letter-spacing:6px; font-weight:bold; color:#0a7cff;">
										{{OTP}}
									</div>

									<p style="color:#F74343;font-size:20px;">
										Ref Code: <strong>{{REF_CODE}}</strong>
									</p>
									<p style="color:#666;font-size:14px;">
										รหัสนี้มีอายุการใช้งานภายใน <strong>5 นาที</strong>
									</p>

									<hr style="border:none;border-top:1px solid #e5e7eb;margin:30px 0;">

									<p style="font-size:13px;color:#888;">
										หากคุณไม่ได้เป็นผู้ร้องขอ OTP นี้ กรุณาเพิกเฉยต่ออีเมลฉบับนี้ เพื่อความปลอดภัย ห้ามเปิดเผยให้ผู้อื่น
									</p>

								</td>
							</tr>

							<!-- Footer -->
							<tr>
								<td style="background:#f9fafb;padding:18px;text-align:center;color:#999;font-size:12px;">
									© 2026 Your Company. All rights reserved.
								</td>
							</tr>

						</table>

					</td>
				</tr>
			</table>

		</body>
	</html>
	`
}
