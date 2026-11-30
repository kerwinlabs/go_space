package services

import (
	"fmt"
)



type EddService interface {
	triggerEdd()
}
type KycService interface {
	triggerKyc()
}	
type CommonService interface {
	// 继承接口
	EddService
	KycService
	checkStatus()	
}

type CommonServiceImpl struct {
}

func (c CommonServiceImpl) checkStatus() {
	fmt.Println("[CommonServiceImpl]checkStatus")
}
func (c CommonServiceImpl) triggerEdd() {
	fmt.Println("[CommonServiceImpl]triggerEdd")
}
func (c CommonServiceImpl) triggerKyc() {
	fmt.Println("[CommonServiceImpl]triggerKyc")
}





