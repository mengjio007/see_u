package v1

type AccountInfo struct {
	AccountId   int64 `json:"account_id,omitempty"`
	UserId      int64 `json:"user_id,omitempty"`
	Balance     int64 `json:"balance,omitempty"`
	Frozen      int64 `json:"frozen,omitempty"`
	TotalIncome int64 `json:"total_income,omitempty"`
	TotalExpense int64 `json:"total_expense,omitempty"`
	CreatedAt   int64 `json:"created_at,omitempty"`
	UpdatedAt   int64 `json:"updated_at,omitempty"`
}

type CreateAccountRequest struct {
	UserId int64 `json:"user_id,omitempty"`
}

type GetAccountRequest struct {
	UserId int64 `json:"user_id,omitempty"`
}

type GetAccountsRequest struct {
	UserIds []int64 `json:"user_ids,omitempty"`
}

type GetAccountsReply struct {
	Accounts []*AccountInfo `json:"accounts,omitempty"`
}

type DeductRequest struct {
	RequestId   string `json:"request_id,omitempty"`
	UserId      int64  `json:"user_id,omitempty"`
	Amount      int64  `json:"amount,omitempty"`
	BizType     string `json:"biz_type,omitempty"`
	BizId       string `json:"biz_id,omitempty"`
	Description string `json:"description,omitempty"`
}

type DeductReply struct {
	Success bool   `json:"success,omitempty"`
	Balance int64  `json:"balance,omitempty"`
	Message string `json:"message,omitempty"`
}

type RechargeRequest struct {
	RequestId   string `json:"request_id,omitempty"`
	UserId      int64  `json:"user_id,omitempty"`
	Amount      int64  `json:"amount,omitempty"`
	BizType     string `json:"biz_type,omitempty"`
	BizId       string `json:"biz_id,omitempty"`
	Description string `json:"description,omitempty"`
}

type RechargeReply struct {
	Success bool  `json:"success,omitempty"`
	Balance int64 `json:"balance,omitempty"`
}

type TransferRequest struct {
	RequestId   string `json:"request_id,omitempty"`
	FromUserId  int64  `json:"from_user_id,omitempty"`
	ToUserId    int64  `json:"to_user_id,omitempty"`
	Amount      int64  `json:"amount,omitempty"`
	BizType     string `json:"biz_type,omitempty"`
	BizId       string `json:"biz_id,omitempty"`
	Description string `json:"description,omitempty"`
}

type TransferReply struct {
	Success     bool  `json:"success,omitempty"`
	FromBalance int64 `json:"from_balance,omitempty"`
	ToBalance   int64 `json:"to_balance,omitempty"`
}

type FreezeRequest struct {
	RequestId string `json:"request_id,omitempty"`
	UserId    int64  `json:"user_id,omitempty"`
	Amount    int64  `json:"amount,omitempty"`
	BizType   string `json:"biz_type,omitempty"`
	BizId     string `json:"biz_id,omitempty"`
}

type FreezeReply struct {
	Success bool  `json:"success,omitempty"`
	Balance int64 `json:"balance,omitempty"`
	Frozen  int64 `json:"frozen,omitempty"`
}

type UnfreezeRequest struct {
	RequestId string `json:"request_id,omitempty"`
	UserId    int64  `json:"user_id,omitempty"`
	Amount    int64  `json:"amount,omitempty"`
	Deduct    bool   `json:"deduct,omitempty"`
	BizType   string `json:"biz_type,omitempty"`
	BizId     string `json:"biz_id,omitempty"`
}

type UnfreezeReply struct {
	Success bool  `json:"success,omitempty"`
	Balance int64 `json:"balance,omitempty"`
	Frozen  int64 `json:"frozen,omitempty"`
}

type GetLedgerRequest struct {
	UserId    int64 `json:"user_id,omitempty"`
	StartTime int64 `json:"start_time,omitempty"`
	EndTime   int64 `json:"end_time,omitempty"`
	Page      int32 `json:"page,omitempty"`
	PageSize  int32 `json:"page_size,omitempty"`
}

type GetLedgerReply struct {
	Items []*LedgerItem `json:"items,omitempty"`
	Total int64        `json:"total,omitempty"`
}

type LedgerItem struct {
	Id            int64  `json:"id,omitempty"`
	RequestId     string `json:"request_id,omitempty"`
	UserId        int64  `json:"user_id,omitempty"`
	Type          int32  `json:"type,omitempty"`
	Amount        int64  `json:"amount,omitempty"`
	BalanceBefore int64  `json:"balance_before,omitempty"`
	BalanceAfter  int64  `json:"balance_after,omitempty"`
	BizType       string `json:"biz_type,omitempty"`
	BizId         string `json:"biz_id,omitempty"`
	Description   string `json:"description,omitempty"`
	CreatedAt     int64  `json:"created_at,omitempty"`
}

func (x *AccountInfo) Reset()           {}
func (x *CreateAccountRequest) Reset()  {}
func (x *GetAccountRequest) Reset()     {}
func (x *GetAccountsRequest) Reset()    {}
func (x *GetAccountsReply) Reset()      {}
func (x *DeductRequest) Reset()         {}
func (x *DeductReply) Reset()           {}
func (x *RechargeRequest) Reset()       {}
func (x *RechargeReply) Reset()         {}
func (x *TransferRequest) Reset()       {}
func (x *TransferReply) Reset()         {}
func (x *FreezeRequest) Reset()         {}
func (x *FreezeReply) Reset()           {}
func (x *UnfreezeRequest) Reset()       {}
func (x *UnfreezeReply) Reset()         {}
func (x *GetLedgerRequest) Reset()      {}
func (x *GetLedgerReply) Reset()        {}
func (x *LedgerItem) Reset()            {}
