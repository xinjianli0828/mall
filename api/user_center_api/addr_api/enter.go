package addr_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

type AddrApi struct {
}

type AddrCreateRequest struct {
	Name       string `json:"name" binding:"required,max=16"`
	Tel        string `json:"tel" binding:"required,max=16"`
	Addr       string `json:"addr" binding:"required,max=32"`       // 大的地址
	DetailAddr string `json:"detailAddr" binding:"required,max=64"` // 详细地址
}

func (AddrApi) AddrCreateView(c *gin.Context) {
	cr := middleware.GetBind[AddrCreateRequest](c)

	user, err := middleware.GetUser(c)
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	// 四个信息不能完全一样
	var model models.AddrModel
	err = global.DB.Take(&model, "name = ? and tel = ? and addr = ? and detail_addr = ?", cr.Name, cr.Tel, cr.Addr, cr.DetailAddr).Error
	if err == nil {
		res.FailWithMsg("和上一次配置的收货地址完全一样，请修改", c)
		return
	}

	addrModel := models.AddrModel{
		UserID:     user.ID,
		Name:       cr.Name,
		Tel:        cr.Tel,
		Addr:       cr.Addr,
		DetailAddr: cr.DetailAddr,
	}
	// 如果是第一次插入，那就是默认地址
	err = global.DB.Take(&model, "user_id = ?", user.ID).Error
	if err != nil {
		addrModel.IsDefault = true
	}
	err = global.DB.Create(&addrModel).Error
	if err != nil {
		res.FailWithMsg("收货地址保存失败", c)
		return
	}

	res.OkWithMsg("收货地址保存成功", c)

}

func (AddrApi) AddrListView(c *gin.Context) {
	var cr = middleware.GetBind[models.PageInfo](c)

	claims := middleware.GetAuth(c)

	_list, count, _ := common.QueryList(models.AddrModel{
		UserID: claims.UserID,
	}, common.QueryOption{
		PageInfo: cr,
	})
	res.OkWithList(_list, count, c)
}

type AddrUpdateRequest struct {
	ID         uint   `json:"id" binding:"required"`
	Name       string `json:"name" binding:"required,max=16"`
	Tel        string `json:"tel" binding:"required,max=16"`
	Addr       string `json:"addr" binding:"required,max=32"`       // 大的地址
	DetailAddr string `json:"detailAddr" binding:"required,max=64"` // 详细地址
}

func (AddrApi) AddrUpdateView(c *gin.Context) {
	cr := middleware.GetBind[AddrUpdateRequest](c)

	user, err := middleware.GetUser(c)
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	var model models.AddrModel
	err = global.DB.Take(&model, "user_id = ? and id = ?", user.ID, cr.ID).Error
	if err != nil {
		res.FailWithMsg("地址不存在", c)
		return
	}

	// 完全没改
	if model.Name == cr.Name ||
		model.Tel == cr.Tel ||
		model.Addr == cr.Addr ||
		model.DetailAddr == cr.DetailAddr {
		res.OkWithMsg("地址修改成功", c)
		return
	}
	// 改了之后的，和之前的一样

	// 四个信息不能完全一样
	var m1 models.AddrModel
	err = global.DB.Take(&m1, "name = ? and tel = ? and addr = ? and detail_addr = ? and id <> ?", cr.Name, cr.Tel, cr.Addr, cr.DetailAddr, cr.ID).Error
	if err == nil {
		res.FailWithMsg("此次修改和之前配置的收货地址完全一样，请修改", c)
		return
	}

	addrModel := models.AddrModel{
		Name:       cr.Name,
		Tel:        cr.Tel,
		Addr:       cr.Addr,
		DetailAddr: cr.DetailAddr,
	}
	err = global.DB.Model(&model).Updates(addrModel).Error
	if err != nil {
		res.FailWithMsg("收货地址更新失败", c)
		return
	}

	res.OkWithMsg("收货地址更新成功", c)

}

func (AddrApi) DefaultAddrView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)

	user, err := middleware.GetUser(c)
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	var model models.AddrModel
	err = global.DB.Take(&model, "user_id = ? and id = ?", user.ID, cr.ID).Error
	if err != nil {
		res.FailWithMsg("地址不存在", c)
		return
	}

	// 先把当前的地址设置为默认地址
	global.DB.Model(&model).Update("is_default", true)

	// 把之前的默认地址，改为一般地址
	var list []models.AddrModel
	global.DB.Find(&list, "user_id = ? and is_default = ? and id <> ?", user.ID, true, model.ID)
	if len(list) > 0 {
		global.DB.Model(&list).Update("is_default", false)
	}

	res.OkWithMsg("默认地址修改成功", c)

}

func (AddrApi) AddrRemoveView(c *gin.Context) {
	cr := middleware.GetBind[models.IDListRequest](c)

	claims := middleware.GetAuth(c)
	var list []models.AddrModel
	global.DB.Find(&list, "user_id = ? and id in ?", claims.UserID, cr.IDList)
	if len(list) > 0 {
		global.DB.Delete(&list)
	}
	msg := fmt.Sprintf("地址删除成功，共删除%d个", len(list))

	res.OkWithMsg(msg, c)

}
