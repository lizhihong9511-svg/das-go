package tcontrolticket

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TControlTicket) TControlTicketValidate() map[string][]string {
	rules := map[string][]string{
		"id":   {"numeric"},
		"type": {"numeric"},
	}

	messages := map[string][]string{
		"id":   {"numeric:程并控票id必须为数字"},
		"type": {"numeric:票类型,1:并控;2:程控:3:群控;默认1必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}
