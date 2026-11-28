package tsyssetting

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/biztext"
	businesstext "git.utapp.cn/das-go/internal/das-config-server/biztext/business"
	"git.utapp.cn/das-go/internal/pkg/businesslang"
	"git.utapp.cn/das-go/internal/pkg/messages"
	"gorm.io/gorm"
	"strings"
)

// DefaultGroupName is deployment-scoped, independent of request headers.
func DefaultGroupName() (string, error) {
	if err := biztext.Register(); err != nil {
		return "", err
	}
	text, found, err := messages.RenderBusiness(businesstext.SettingOtherGroup, businesslang.Current(), nil)
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("system setting default group resource is missing")
	}
	return text, nil
}
func (s *TSysSetting) FillDefaultGroup() error {
	if strings.TrimSpace(s.Groups) != "" {
		return nil
	}
	group, err := DefaultGroupName()
	if err != nil {
		return err
	}
	s.Groups = group
	return nil
}

// BeforeSave makes normal application writes explicit; raw SQL keeps a neutral
// database default. AfterFind supplies the same display fallback for raw writers.
func (s *TSysSetting) BeforeSave(*gorm.DB) error { return s.FillDefaultGroup() }
func (s *TSysSetting) AfterFind(*gorm.DB) error  { return s.FillDefaultGroup() }
