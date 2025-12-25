package injiAndPc

import (
	"fmt"
	"reflect"
	"time"

	"github.com/teou/implmap"
	"github.com/teou/inji"
)

func init() {
	implmap.Add("address", reflect.TypeOf((*Address)(nil)))
}

type Address struct {
	Province string
	City     string
}

type User struct {
	Addr *Address `inject:"address"`
	Name string   `inject:"stuName"`
	Age  int      `inject:"stuAge"`
}

func (u *User) Start() (err error) {

	fmt.Println("user start")
	fmt.Println(*u)
	return nil
}

func (u *User) Close() {
	fmt.Println("user stop")
}
func Action() {
	// 1. 初始化对象池
	inji.InitDefault()

	// 2. 注入
	inji.RegisterOrFail("stuName", "kkk")
	inji.Reg("stuAge", 18)

	inji.RegisterOrFail("stu", &User{})
	// 3. 获取对象

	val, ok := inji.Find("stu")
	if ok {
		user := val.(*User)
		fmt.Println(*user)

		fmt.Println(user.Addr.City)
		fmt.Println(user.Addr.Province)
	}
	time.Sleep(time.Second * 3)
	inji.Close()
	time.Sleep(time.Second * 3)
}
