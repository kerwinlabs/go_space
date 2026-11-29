package model

type User struct {
	Name string
	Age  int
}

type teacher struct {
	Name string
	Course string
}

// 工厂模式 解决访问不了teacher结构体的问题
func NewTeacher(name string, course string) *teacher {
	return &teacher{
		Name: name,
		Course: course,
		}
}
