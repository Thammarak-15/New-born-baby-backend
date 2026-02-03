package create

import (
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPassword "new-born-baby-backend/helpers/password"
	models "new-born-baby-backend/integration/entities_model"
	"strings"
	// "github.com/golang-jwt/jwt/v4"
	// uuid "github.com/satori/go.uuid"
)

func (service *CreateService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	// claimJwt := c.GetJWT()
	// claims := claimJwt.Claims.(jwt.MapClaims)
	// roleId := claims["role_id"].(string)

	result := responseApi.Result{}

	checkMember, _ := service.MemberRepository.GetByUsername(request.Username)
	if checkMember != nil {
		result.SetRequestAlreadyExist("Member")
		return result, fmt.Errorf("Username Is Already")
	}

	// เผื่อใส่ role มาเอง
	setRole := strings.TrimSpace(request.RoleId)
	// if setRole == "" {
	// 	// ถ้าเป็น super admin(1) จะเพิ่ม admin(2) ถ้าเป็น admin(2) จะเพิ่ม user(3)
	// 	checkRole := map[string]string{
	// 		"1": "admin",
	// 		"2": "user",
	// 	}

	// 	getRole, _ := service.RoleRepository.GetByName(checkRole[roleId])
	// 	if getRole == nil {
	// 		result.SetInternalServerError()
	// 		c.SendResponse(http.StatusInternalServerError, result)
	// 		return
	// 	}

	// 	setRole = getRole.RoleId
	// }

	password := helperPassword.GenPassword()
	hashPassword, _ := helperPassword.HashPassword(password)

	createData := models.Member{
		Username:  request.Username,
		Password:  hashPassword,
		Firstname: request.Firstname,
		Lastname:  request.Lastname,
		Email:     request.Email,
		Phone:     request.Phone,
		RoleId:    setRole,
	}

	isActive := false
	if strings.ToLower(strings.TrimSpace(request.IsActive)) == "y" {
		isActive = true
	}
	createData.IsActive = isActive

	isOneId := false
	if strings.ToLower(strings.TrimSpace(request.IsOneId)) == "y" {
		isOneId = true
	}
	createData.IsOneId = isOneId

	if err := service.MemberRepository.Create(createData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getMember, _ := service.MemberRepository.GetByUsername(createData.Username)
	if getMember == nil {
		result.SetInternalServerError()
		return result, fmt.Errorf("Not Found Member")
	}

	// titleEmail := "แจ้งข้อมูลสำหรับเข้าใช้งานระบบ"
	// headerEmail := "แจ้งข้อมูลสำหรับเข้าใช้งานระบบ"
	// descEmail := "ทางระบบได้ทำการสร้างบัญชีผู้ใช้งานสำหรับท่าน"
	// descBoxEmail := `
	// 	<p><strong>ข้อมูลสำหรับเข้าใช้งานระบบ</strong></p>
	// 	<p>username : <strong>` + createData.Username + `</strong></p>
	// 	<p>password : <strong class="password-bg">` + password + `</strong></p>
	// 	<p>ลิงก์เข้าสู่ระบบ : <strong>{{system_url}}</strong></p>
	// `
	// descFooterEmail := "เพื่อความปลอดภัยของบัญชี กรุณาเก็บข้อมูลนี้เป็นความลับ ไม่เปิดเผยแก่บุคคลอื่น"

	// // เผื่อกรณีสร้าง user ในหน้า aed แล้วแนบ aed_uid มาจะเพิ่มเข้า aed_member ให้เลย
	// if request.AedUid != "" {
	// 	titleEmail += " และมอบหมายดูแลเครื่อง AED"
	// 	headerEmail += " และมอบหมายดูแลเครื่อง AED"
	// 	descEmail += " ได้รับมอบหมายให้เป็นผู้ดูแลเครื่อง AED เพิ่มในความรับผิดชอบของท่าน เพื่อให้สามารถตรวจสอบ ดูแลและติดตามสถานะการใช้งานได้อย่างมีประสิทธิภาพ"
	// 	descBoxEmail += `
	// 		<br>
	// 		<p><strong>รายละเอียดเครื่อง AED ที่ได้รับมอบหมาย</strong></p>
	// 		<p>รหัสเครื่อง : <strong>{{serial_number}}</strong></p>
	// 		<p>ชื่อเครื่อง : <strong>{{name}}</strong></p>
	// 		<p>ที่ตั้ง : <strong>{{address}}</strong></p>
	// 		<p>วันที่หมดอายุ pad : <strong>{{pad_exp_str}}</strong></p>
	// 		<p>วันที่หมดอายุ battery : <strong>{{battery_exp_str}}</strong></p>
	// 	`
	// 	descFooterEmail += " และเข้าสู่ระบบเพื่อตรวจสอบข้อมูลเครื่อง AED และดำเนินการดูแลตามขั้นตอนที่กำหนด"

	// 	aedUid, err := uuid.FromString(request.AedUid)
	// 	if err != nil {
	// 		result.SetBadRequest("aed_uid Format Invalid", "aed_uid Format Invalid")
	// 		c.SendResponse(http.StatusBadRequest, result)
	// 		return
	// 	}

	// 	createDataAedMember := models.AedMember{
	// 		AedUID:    &aedUid,
	// 		MemberUID: &getMember.Uid,
	// 	}
	// 	aedMember, err := service.AedMemberRepository.Create(createDataAedMember)
	// 	if err != nil {
	// 		result.SetInternalServerError()
	// 		c.SendResponse(http.StatusInternalServerError, result)
	// 		return
	// 	}
	// 	_ = aedMember
	// }

	// descEmail += " กรุณาใช้ข้อมูลด้านล่างนี้เพื่อเข้าสู่ระบบ และเปลี่ยนรหัสผ่านใหม่ทันทีหลังจากเข้าสู่ระบบครั้งแรก"

	// requestSendMail := helperEmail.RequestSendMailTemplateDefualtModel{
	// 	SubjectEmail:    titleEmail,
	// 	ReceiverEmail:   getMember.Email,
	// 	TitleEmail:      titleEmail,
	// 	HeaderEmail:     headerEmail,
	// 	DescEmail:       descEmail,
	// 	DescBoxEmail:    descBoxEmail,
	// 	DescFooterEmail: descFooterEmail,
	// }
	// helperEmail.SendMailTemplateDefualt(requestSendMail)

	resultData := ResultModel{
		Uid:       getMember.Uid.String(),
		Username:  getMember.Username,
		Password:  password,
		Firstname: getMember.Firstname,
		Lastname:  getMember.Lastname,
		Email:     getMember.Email,
		Phone:     getMember.Phone,
		RoleId:    getMember.RoleId,
		IsActive:  getMember.IsActive,
		IsOneId:   getMember.IsOneId,
	}

	result.SetOK(resultData)
	return result, nil
}
