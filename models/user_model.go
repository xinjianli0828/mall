package models

import (
	"fmt"
	"gorm.io/gorm"
	"mall/models/ctype"
)

// UserModel 用户
type UserModel struct {
	Model
	Username string     `gorm:"size:16" json:"username"`
	Nickname string     `gorm:"size:32" json:"nickname"`
	Password string     `gorm:"size:64" json:"-"`
	Avatar   string     `gorm:"size:128" json:"avatar"`
	Email    string     `gorm:"size:64" json:"email"`
	RoleID   ctype.Role `json:"roleID"` // 1 管理员 2 普通用户

}

func (u UserModel) BeforeDelete(tx *gorm.DB) error {
	fmt.Printf("删除用户%v之前\n", u.Username)

	return nil
}
