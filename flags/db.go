package flags

import (
	"mall/global"
	"mall/models"
	"github.com/sirupsen/logrus"
)

func MigrateDB() {
	err := global.DB.AutoMigrate(&models.UserModel{})
	if err != nil {
		logrus.Errorf("表结构迁移失败 %s", err)
		return
	}
	logrus.Infof("表结构迁移成功")
}
