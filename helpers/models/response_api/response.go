package responseapi

type Result struct {
	Status     string      `json:"status" example:"200"`
	MessageEn  string      `json:"message_en" example:"Success"`
	MessageTH  string      `json:"message_th" example:"สำเร็จ"`
	Data       interface{} `json:"data,omitempty"`
	Pagination interface{} `json:"pagination,omitempty"`
}

type Pagination struct {
	TotalData  int `json:"total_data"`
	TotalCount int `json:"total_count"`
}

type ResultOK struct {
	Status    string      `json:"status" example:"200"`
	MessageEn string      `json:"message_en" example:"Success"`
	MessageTH string      `json:"message_th" example:"สำเร็จ"`
	Data      interface{} `json:"data"`
}

type ResultBadRequest struct {
	Status    string      `json:"status" example:"400"`
	MessageEn string      `json:"message_en" example:"bad_request"`
	MessageTH string      `json:"message_th" example:"การร้องขอไม่ถูกต้อง"`
	Data      interface{} `json:"data"`
}

type ResultUnAuth struct {
	Status    string      `json:"status" example:"401"`
	MessageEn string      `json:"message_en" example:"invalid_or_expired_jwt"`
	MessageTH string      `json:"message_th" example:"token ไม่ถูกต้องหรือหมดอายุ"`
	Data      interface{} `json:"data"`
}

type ResultInternalServerError struct {
	Status    string      `json:"status" example:"500"`
	MessageEn string      `json:"message_en" example:"internal_serve_error"`
	MessageTH string      `json:"message_th" example:"พบข้อผิดพลาดภายในเซิร์ฟเวอร์ กรุณาติดต่อเจ้าหน้าที่"`
	Data      interface{} `json:"data"`
}

type ResultAlreadyExist struct {
	Status    string      `json:"status" example:"409"`
	MessageEn string      `json:"message_en" example:"already_exist"`
	MessageTH string      `json:"message_th" example:"มีข้อมูล ในระบบอยู่เเล้ว"`
	Data      interface{} `json:"data"`
}

func (m *Result) SetOK(data interface{}) {
	m.Status = "200"
	m.MessageEn = "Success"
	m.MessageTH = "สำเร็จ"
	m.Data = data
}

func (m *Result) SetOKGetAll(data interface{}, pagination Pagination) {
	m.Status = "200"
	m.MessageEn = "Success"
	m.MessageTH = "สำเร็จ"
	m.Data = data
	m.Pagination = pagination
}

func (m *Result) SetBadRequest(msgEn, msgTH string) {
	m.Status = "400"
	m.MessageEn = msgEn
	m.MessageTH = msgTH
	m.Data = nil
}

func (m *Result) SetRequestInvalidFormat() {
	m.Status = "400"
	m.MessageEn = "bad_request"
	m.MessageTH = "รูปแบบการร้องขอไม่ถูกต้อง"
	m.Data = nil
}

func (m *Result) SetUnAuth() {
	m.Status = "401"
	m.MessageEn = "invalid_or_expired_jwt"
	m.MessageTH = "token ไม่ถูกต้องหรือหมดอายุ"
	m.Data = nil
}

func (m *Result) SetNotFound(val string) {
	m.Status = "404"
	m.MessageEn = "not_found"
	m.MessageTH = "ไม่พบข้อมูล " + val
	m.Data = nil
}

func (m *Result) SetNotFoundResponse(msgEn, msgTH string) {
	m.Status = "404"
	m.MessageEn = msgEn
	m.MessageTH = msgTH
	m.Data = nil
}

func (m *Result) SetRequestAlreadyExist(val string) {
	m.Status = "409"
	m.MessageEn = "already_exist"
	m.MessageTH = "มีข้อมูล " + val + " ในระบบอยู่เเล้ว"
	m.Data = nil
}

func (m *Result) SetRequestAlreadyExistMessage(msgEn, msgTH string) {
	m.Status = "409"
	m.MessageEn = msgEn
	m.MessageTH = msgTH
	m.Data = nil
}

func (m *Result) SetExternalServiceError(val string) {
	m.Status = "460"
	m.MessageEn = "external_api_error"
	m.MessageTH = "พบข้อผิดพลาดจากเซิร์ฟเวอร์ปลายทาง : " + val
	m.Data = nil
}

func (m *Result) SetExternalServiceErrorMessage(msgEn, msgTH string) {
	m.Status = "460"
	m.MessageEn = msgEn
	m.MessageTH = msgTH
	m.Data = nil
}

func (m *Result) SetInternalServerError() {
	m.Status = "500"
	m.MessageEn = "internal_server_error"
	m.MessageTH = "พบข้อผิดพลาดภายในเซิร์ฟเวอร์ กรุณาติดต่อเจ้าหน้าที่"
	m.Data = nil
}

func (m *Result) SetInternalServerErrorMessage(msgEn, msgTH string) {
	m.Status = "500"
	m.MessageEn = msgEn
	m.MessageTH = msgTH
	m.Data = nil
}

func (m *Result) SetIsWrongResponse() {
	m.Status = "403"
	m.MessageEn = "Password is wrong."
	m.MessageTH = "รหัสผ่านไม่ถูกต้อง"
	m.Data = nil
}

func (m *Result) SetForbiddenResponse(msgEn, msgTH string) {
	m.Status = "403"
	m.MessageEn = msgEn
	m.MessageTH = msgTH
	m.Data = nil
}

func (m *Result) SetUnauthorizedResponse() {
	m.Status = "401"
	m.MessageEn = "Unauthorized"
	m.MessageTH = "ไม่ผ่านการตรวจสอบสิทธิ์"
	m.Data = nil
}
