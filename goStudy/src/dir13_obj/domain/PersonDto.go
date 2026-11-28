package domain

import (
	"fmt"
)

type Company struct {
	Name          string
	Remark        string
	TotalEmployee int
}

func (c Company) Say1() {
	fmt.Println("[Say1]我是公开的" + c.Name)
}

func (c Company) say2() {
	fmt.Println("[say2]我是私有的" + c.Name)
}

// 打印自动调用 fmt &company
func (c *Company) String() string {
	str := fmt.Sprintf("Name:%s,Remark:%s,totalEmployee:%d", c.Name, c.Remark, c.TotalEmployee)
	return str
}
