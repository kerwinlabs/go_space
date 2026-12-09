package services

import (
	"fmt"
)


type ComplianceService interface {
	// 空接口可以接受任何类型的对象  这？？？有啥用呢？？？
}

type EddService interface {
	TriggerEdd()
}
type KycService interface {
	TriggerKyc()
}	
type CommonService interface {
	// 继承接口
	EddService
	KycService
	CheckStatus()	
}

type CommonServiceImpl struct {
}

// 必须把接口的方法全部实现 才能用 接口类型 = 实现类的对象 否则编译报错
func (c CommonServiceImpl) CheckStatus() {
	fmt.Println("[CommonServiceImpl]checkStatus")
}
func (c CommonServiceImpl) TriggerEdd() {
	fmt.Println("[CommonServiceImpl]triggerEdd")
}
func (c CommonServiceImpl) TriggerKyc() {
	fmt.Println("[CommonServiceImpl]triggerKyc")
}





