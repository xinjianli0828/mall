package data_api

import (
	"github.com/gin-gonic/gin"
	"mall/utils/computer"
	"mall/utils/res"
)

type Computer struct {
	CupPercent  float64 `json:"cupPercent"`
	MenPercent  float64 `json:"menPercent"`
	DiskPercent float64 `json:"diskPercent"`
}

func (DataApi) ComputerView(c *gin.Context) {
	var data = Computer{
		CupPercent:  computer.GetCpuPercent(),
		MenPercent:  computer.GetMemPercent(),
		DiskPercent: computer.GetDiskPercent(),
	}
	res.OkWithData(data, c)
	return
}
