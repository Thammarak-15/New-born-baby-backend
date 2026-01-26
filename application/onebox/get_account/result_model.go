package getaccount

type ResultModel struct {
	Status          string   `json:"status"`
	Message         string   `json:"message"`
	TransactionCode string   `json:"transaction_code"`
	Result          []Result `json:"result"`
}

type Result struct {
	AccountId   string `json:"account_id"`
	AccountName string `json:"account_name"`
	BranchNo    string `json:"branch_no"`
	BusinessId  string `json:"business_id"`
	Email       string `json:"email"`
	TaxId       string `json:"taxid"`
}
